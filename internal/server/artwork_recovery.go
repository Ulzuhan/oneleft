package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"github.com/Ulzuhan/oneleft/internal/library"
)

// ArtworkReport contains counts only. No title, account information, hash or
// matching image is logged. This operation must be explicitly requested.
type ArtworkReport struct{ Eligible, Matched, Updated, Unmatched int }

type visibleEdition struct {
	name, system, kind string
	art                int
}

// Existing snapshots predate provenance. Only consider unambiguous pairs,
// already visible on the selected public page, with a saved cover.
func missingArtwork(rec *record, view showcase) map[visibleEdition]string {
	available := map[visibleEdition]string{}
	for i := range rec.Games {
		g := &rec.Games[i]
		for _, c := range g.Copies {
			key := visibleEdition{g.Name, c.Sys, c.Kind, g.Art}
			if old, ok := available[key]; ok && old != g.Cover || g.ArtChosen {
				available[key] = ""
			} else {
				available[key] = g.Cover
			}
		}
	}
	out := map[visibleEdition]string{}
	for _, entry := range view.Owned {
		k := visibleEdition{entry.Title, entry.Sys, entry.Kind, entry.Art}
		if url := available[k]; entry.Poster == "" && strings.HasPrefix(url, "/api/v1/photos/") {
			out[k] = url
		}
	}
	return out
}

// VerifyPublicArt is operator-only. Never run it on a visitor request or in a
// recurring job. Only public titles go to the provider. Incoming artwork is
// re-encoded exactly like the original MCP selection and compared locally.
// A matching name, dimensions or presumed source are never proof.
func (s *Server) VerifyPublicArt(ctx context.Context, alias string, apply bool) (ArtworkReport, error) {
	var report ArtworkReport
	if !strings.HasPrefix(alias, "@") || !aliasRule.MatchString(alias[1:]) || !s.igdbEnabled() {
		return report, invalid
	}
	id, owner, err := s.activeBoard(ctx, alias)
	if err != nil {
		return report, err
	}
	var version int
	var revision string
	var view showcase
	var art artwork
	var pending map[visibleEdition]string
	var shelfVersion int
	linked := map[int]string{}
	err = s.transaction(ctx, func(tx *sql.Tx) error {
		var data []byte
		if e := tx.QueryRow(`SELECT revision,snapshot FROM showcases WHERE id=? AND owner=? AND alias=? AND audience='public' AND (expires=0 OR expires>?) AND coalesce(json_extract(CAST(config AS TEXT),'$.unlisted'),0)=0`, id, owner, alias[1:], now()).Scan(&revision, &data); e != nil {
			return e
		}
		if json.Unmarshal(data, &view) != nil || view.Audience != "public" {
			return invalid
		}
		rec, e := load(ctx, tx, owner)
		if e != nil {
			return e
		}
		version = rec.Version
		pending = missingArtwork(&rec, view)
		art, e = artworkFor(tx, owner, "public")
		if e != nil || len(view.Wishes) == 0 {
			return e
		}
		// For wishes use only existing verified catalogue art. Never send a
		// wish to an external provider or widen the published selection.
		h, e := readShelf(ctx, tx, owner)
		if e != nil {
			return e
		}
		shelfVersion = h.Revision
		idx := indexGiftGames(&rec)
		live := map[string]wish{}
		for _, w := range h.Wishes {
			if !w.Complete && w.Audience == "public" {
				live[w.ID] = w
			}
		}
		for i, row := range view.Wishes {
			w, ok := live[row.ID]
			if !ok || row.Poster != "" || row.Title != w.Title || row.Sys != w.Sys {
				continue
			}
			if g := idx.match(w.edition); g != nil {
				if token := art.forGame(g); token != "" {
					linked[i] = token
					report.Eligible++
					report.Matched++
				}
			}
		}
		return nil
	})
	if err != nil {
		return report, err
	}
	// The network is never called inside a transaction.
	checked := map[string]bool{}
	var found []providerArt
	size := 0
	for _, row := range view.Owned {
		key := visibleEdition{row.Title, row.Sys, row.Kind, row.Art}
		url := pending[key]
		if url == "" || checked[url] {
			continue
		}
		checked[url] = true
		report.Eligible++
		if art[url] != "" {
			report.Matched++
			continue
		}
		if report.Eligible > 2048 {
			return report, errLimit
		}
		term := library.Normalize(row.Title)
		if len(term) < 2 || !library.Title(row.Title, 240) {
			report.Unmatched++
			continue
		}
		var current bool
		if e := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM showcases p JOIN owners o USING(owner) WHERE p.id=? AND p.revision=? AND p.owner=? AND o.version=? AND length(o.authorization)>0 AND (p.expires=0 OR p.expires>?))`, id, revision, owner, version, now()).Scan(&current); e != nil {
			return report, e
		}
		if !current {
			return report, conflict
		}
		f := coverFilter{System: row.Sys}
		entries, e := s.coverTitles(ctx, row.Title, term, f)
		if e != nil {
			return report, e
		}
		match := false
		for _, candidate := range rankCovers(entries, term, f) {
			var jpg providerArt
			jpg, e = s.fetchArt(ctx, "verify-public-art", candidate.Image)
			if e == errLimit {
				select {
				case <-ctx.Done():
					return report, ctx.Err()
				case <-time.After(time.Minute):
				}
				jpg, e = s.fetchArt(ctx, "verify-public-art", candidate.Image)
			}
			if e != nil {
				return report, e
			}
			if "/api/v1/photos/"+photoID(jpg.jpeg) != url {
				continue
			}
			size += len(jpg.jpeg)
			if size > 64<<20 {
				return report, errCapacity
			}
			found = append(found, jpg)
			match = true
			break
		}
		if match {
			report.Matched++
		} else {
			report.Unmatched++
		}
	}
	if !apply || report.Matched == 0 {
		return report, nil
	}
	if err = s.membership(ctx, owner); err != nil {
		return report, err
	}
	updated := 0
	err = s.transaction(ctx, func(tx *sql.Tx) error {
		var current int
		if e := tx.QueryRow("SELECT version FROM owners WHERE owner=?", owner).Scan(&current); e != nil {
			return e
		}
		if current != version {
			return conflict
		}
		if len(linked) > 0 {
			h, e := readShelf(ctx, tx, owner)
			if e != nil {
				return e
			}
			if h.Revision != shelfVersion {
				return conflict
			}
			for i, token := range linked {
				view.Wishes[i].Poster = token
				updated++
			}
		}
		if e := storeArt(tx, owner, found); e != nil {
			return e
		}
		trusted, e := artworkFor(tx, owner, "public")
		if e != nil {
			return e
		}
		for i, g := range view.Owned {
			if g.Poster != "" {
				continue
			}
			if token := trusted[pending[visibleEdition{g.Title, g.Sys, g.Kind, g.Art}]]; token != "" {
				view.Owned[i].Poster = token
				updated++
			}
		}
		// Update only the snapshot and polling revision. Never rebuild from the
		// current collection or change membership, links, settings or publication time.
		data := encoded(view)
		if len(data) > 12<<20 {
			return errCapacity
		}
		titles, covers := artworkTotals(view)
		result, e := tx.Exec(`UPDATE showcases SET snapshot=?,revision=?,config=CAST(json_set(CAST(config AS TEXT),'$.titles',?,'$.artworkTitles',?) AS BLOB) WHERE id=? AND revision=? AND owner=? AND alias=? AND audience='public' AND (expires=0 OR expires>?) AND coalesce(json_extract(CAST(config AS TEXT),'$.unlisted'),0)=0`, data, randID(), titles, covers, id, revision, owner, alias[1:], now())
		if e != nil {
			return e
		}
		if n, _ := result.RowsAffected(); n != 1 {
			return conflict
		}
		return nil
	})
	if err == nil {
		report.Updated = updated
	}
	return report, err
}
