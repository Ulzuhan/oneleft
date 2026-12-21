package server

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/Ulzuhan/oneleft/internal/library"
	"github.com/Ulzuhan/oneleft/internal/platform"
)

type coverScan struct {
	ID     int    `json:"gameId,omitempty"`
	All    bool   `json:"includeExisting,omitempty"`
	System string `json:"system,omitempty"`
	Offset int    `json:"offset,omitempty"`
	Limit  int    `json:"limit,omitempty"`
}

func (s *Server) coverStatus(ctx context.Context, c grant, q coverScan) (m, error) {
	if q.System != "" && !platform.Known(q.System) {
		return nil, invalid
	}
	rec, e := load(ctx, s.db, c.owner)
	if e != nil {
		return nil, e
	}
	items := []m{}
	art, e := artworkFor(s.db, c.owner, "public")
	if e != nil {
		return nil, e
	}
	_, limit, e := page(0, q.Limit, 100)
	if e != nil || q.Offset < 0 || q.Offset > 50000 {
		return nil, invalid
	}
	total := 0
	for i := range rec.Games {
		g := &rec.Games[i]
		if q.ID != 0 && g.ID != q.ID || q.ID == 0 && (len(g.Copies) == 0 || !q.All && (g.Cover != "" || g.ArtChosen)) || q.System != "" && !slices.Contains(g.Platforms, q.System) {
			continue
		}
		total++
		if total <= q.Offset || len(items) >= limit {
			continue
		}
		photos := []string{}
		for _, cp := range g.Copies {
			if cp.Photo != "" {
				photos = append(photos, cp.ID)
			}
		}
		items = append(items, m{"gameId": g.ID, "title": g.Name, "year": g.Year, "systems": g.Platforms, "verifiedIGDB": art.forGame(g) != "", "hasCover": g.Cover != "", "artChosen": g.ArtChosen, "copyPhotos": photos})
	}
	recent, e := readHistory(ctx, s.db, c.owner)
	if e != nil {
		return nil, e
	}
	recent = slices.DeleteFunc(recent, func(v m) bool { return v["kind"] != "covers" })
	return m{"entries": items, "total": total, "offset": q.Offset, "reversible": recent, "upload": "Use upload:true to let the owner add an image from the secure review page. No file or URL is sent to the assistant."}, nil
}

type coverQuery struct {
	coverFilter
	Game int    `json:"gameId" jsonschema:"Destination OneLeft record, even if you are searching for a different edition. Its saved title will stay unchanged."`
	From string `json:"fromCandidate,omitempty" jsonschema:"Recheck a temporary IGDB candidate from another game on this same connection against gameId. Use the newly returned candidate. Do not combine with query or igdbSlug."`
}
type option struct {
	Cover   coverResult `json:"cover"`
	Target  string      `json:"target"`
	Release *igdbGame   `json:"release,omitempty"`
}

func coverKey(g *library.Game) string {
	return hash(string(encoded([]any{g.Name, g.Source, g.Year, g.Platforms})))
}
func (s *Server) coverLookup(ctx context.Context, c grant, q coverQuery) (m, error) {
	a, e := access(ctx, s.db, c)
	if e != nil {
		return nil, e
	}
	if !a.IGDB {
		return nil, errForbidden
	}
	rec, e := load(ctx, s.db, c.owner)
	if e != nil {
		return nil, e
	}
	g := rec.Find(q.Game)
	if g == nil {
		return nil, errNotFound
	}
	if q.System != "" && !slices.Contains(g.Platforms, q.System) {
		return nil, invalid
	}
	if q.System == "" && len(g.Platforms) == 1 {
		q.System = g.Platforms[0]
	}
	if q.Year == 0 {
		q.Year = g.Year
	}
	var hits []coverResult
	until := now() + 1800
	if q.From == "" {
		hits, e = s.findCovers(ctx, c.owner, g.Name, q.coverFilter)
		if e != nil {
			return nil, e
		}
	} else {
		if c.scope != writeScope || !s.igdbEnabled() {
			return nil, errForbidden
		}
		if q.Query != "" || q.IGDBSlug != "" || !q.valid() || len(q.From) != 43 {
			return nil, invalid
		}
		if !s.allowed("covers:"+c.owner, 12) {
			return nil, errLimit
		}
		// A proposal only accepts candidates issued for its own destination.
		// Reuse the public release facts, never a local image or prior flags.
		var raw []byte
		var origin int
		var saved option
		e = s.db.QueryRowContext(ctx, `SELECT details,game,expires FROM assistant_images
            WHERE id=? AND connection=? AND task IS NULL AND expires>?`, q.From, c.id, now()).Scan(&raw, &origin, &until)
		if e != nil {
			return nil, e
		}
		prior := rec.Find(origin)
		if json.Unmarshal(raw, &saved) != nil || prior == nil || saved.Target != coverKey(prior) || saved.Release == nil || saved.Release.Cover.Image != saved.Cover.Image {
			return nil, conflict
		}
		hits = rankCovers([]igdbGame{*saved.Release}, library.Normalize(g.Name), q.coverFilter)
		if origin != g.ID {
			for i := range hits {
				hits[i].Flags = append(hits[i].Flags, "reused")
			}
		}
	}
	e = s.transaction(ctx, func(tx *sql.Tx) error {
		rights, e := access(ctx, tx, c)
		if e != nil {
			return e
		}
		if !rights.IGDB {
			return errForbidden
		}
		if until <= now() {
			return conflict
		}
		for i := range hits {
			hit := &hits[i]
			if c.scope == writeScope {
				hit.Candidate = randID()
				if _, e = tx.Exec("INSERT INTO assistant_images(id,connection,game,details,expires) VALUES(?,?,?,?,?)", hit.Candidate, c.id, g.ID, encoded(option{Cover: *hit, Target: coverKey(g), Release: hit.release}), until); e != nil {
					return e
				}
			}
			hit.Image = ""
		}
		return nil
	})
	if e != nil {
		return nil, e
	}
	return m{"gameId": g.ID, "targetTitle": g.Name, "candidates": hits, "expires": until, "provider": "IGDB", "note": "Results are for this gameId only. Warnings compare IGDB metadata with the saved entry and requested filters. Check the artwork in OneLeft. To try a related cover, use query, igdbSlug or fromCandidate with strict false. The saved title will not change."}, nil
}

type coverPick struct {
	Game      int    `json:"gameId"`
	Copy      string `json:"copyId,omitempty" jsonschema:"ID from copyPhotos. Use exactly one source per game."`
	Candidate string `json:"candidate,omitempty" jsonschema:"Temporary result from cover_search"`
	Upload    bool   `json:"upload,omitempty" jsonschema:"Owner selects a local image in OneLeft"`
	Remove    bool   `json:"remove,omitempty"`
	Replace   bool   `json:"replace,omitempty" jsonschema:"Required to change or remove existing artwork"`
}
type coverBatch struct {
	Key   string      `json:"requestId"`
	Items []coverPick `json:"items"`
}

func (s *Server) proposeCovers(ctx context.Context, c grant, q coverBatch) (m, error) {
	return s.prepare(ctx, c, "covers", q.Key, q)
}
func (a *task) candidate(p coverPick) (option, error) {
	var data []byte
	var v option
	if !a.rights.IGDB || !a.server.igdbEnabled() {
		return v, errForbidden
	}
	e := a.tx.QueryRow(`SELECT details FROM assistant_images WHERE id=? AND connection=? AND game=? AND expires>? AND task IS NULL`, p.Candidate, a.client.id, p.Game, now()).Scan(&data)
	if e != nil {
		return v, e
	}
	if json.Unmarshal(data, &v) != nil || !igdbImage.MatchString(v.Cover.Image) {
		return v, invalid
	}
	return v, nil
}
func imageRef(id string, game int) string { return hash("image/" + id + "/" + strconv.Itoa(game)) }

// Retrieve only server-issued IGDB candidates outside the database transaction.
// The effect transaction checks access, receipt, candidate and target again.
func (s *Server) directCoverImages(ctx context.Context, c grant, q coverBatch) (map[string][]byte, error) {
	if len(q.Items) == 0 || len(q.Items) > 12 {
		return nil, invalid
	}
	if !slices.ContainsFunc(q.Items, func(p coverPick) bool { return p.Candidate != "" }) || slices.ContainsFunc(q.Items, func(p coverPick) bool { return p.Upload }) {
		return nil, nil
	}
	ids := map[string]bool{}
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		rights, e := access(ctx, tx, c)
		if e != nil || !rights.Direct {
			return e
		}
		var exists bool
		if e = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM assistant_tasks WHERE connection=? AND key=?)", c.id, q.Key).Scan(&exists); e != nil || exists {
			return e
		}
		a := task{tx: tx, server: s, client: c, rights: rights}
		for _, pick := range q.Items {
			if pick.Candidate == "" {
				continue
			}
			candidate, e := a.candidate(pick)
			if e != nil {
				return e
			}
			ids[candidate.Cover.Image] = true
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	imgs := map[string][]byte{}
	for id := range ids {
		v, e := s.fetchArt(ctx, c.owner, id)
		if e != nil {
			return nil, e
		}
		imgs[id] = v.jpeg
	}
	return imgs, nil
}

func (a *task) covers() error {
	var q coverBatch
	if json.Unmarshal(a.data, &q) != nil || len(q.Items) == 0 || len(q.Items) > 12 {
		return invalid
	}
	games := []library.Game{}
	inputs := map[int]bool{}
	photos := map[string][]byte{}
	var art []providerArt
	picks := []m{}
	for _, p := range q.Items {
		if inputs[p.Game] {
			return invalid
		}
		inputs[p.Game] = true
		if a.apply && slices.Contains(a.skip, p.Game) {
			continue
		}
		sources := 0
		for _, v := range []bool{p.Copy != "", p.Candidate != "", p.Upload, p.Remove} {
			if v {
				sources++
			}
		}
		if sources != 1 {
			return invalid
		}
		g := a.rec.Find(p.Game)
		if g == nil {
			return errNotFound
		}
		if (g.Cover != "" || g.ArtChosen) && !p.Replace {
			return conflict
		}
		if p.Remove && g.Cover == "" && !g.ArtChosen {
			return conflict
		}
		next := *g
		next.Cover = ""
		next.ArtChosen = false
		row := m{"game": g.ID, "title": g.Name, "before": g.Cover, "art": g.Art, "chosen": g.ArtChosen, "systems": g.Platforms}
		switch {
		case p.Remove:
			row["source"] = "remove"
		case p.Copy != "":
			row["source"] = "copy"
			for _, cp := range g.Copies {
				if cp.ID == p.Copy {
					next.Cover = cp.Photo
					row["after"] = cp.Photo
					row["system"] = cp.Sys
					row["edition"] = cp.Edition
				}
			}
			if next.Cover == "" {
				return invalid
			}
		default:
			row["source"] = "upload"
			var providerID string
			if p.Candidate != "" {
				candidate, e := a.candidate(p)
				if e != nil {
					return e
				}
				if candidate.Target != coverKey(g) {
					return conflict
				}
				a.bind(candidate)
				providerID = candidate.Cover.Image
				candidate.Cover.Image = ""
				row["source"], row["candidate"] = "igdb", candidate.Cover
			}
			image := a.images[providerID]
			if image == nil {
				e := a.tx.QueryRow(`SELECT jpeg FROM assistant_images WHERE connection=? AND task=? AND game=? AND id=? AND expires>?`, a.client.id, a.id, g.ID, imageRef(a.id, g.ID), now()).Scan(&image)
				if e != nil && e != sql.ErrNoRows {
					return e
				}
			}
			if len(image) > 0 {
				id := photoID(image)
				next.Cover = "/api/v1/photos/" + id
				if a.apply {
					photos[id] = image
					if providerID != "" {
						art = append(art, providerArt{providerID, image})
					}
				}
				row["after"] = "/api/v1/tasks/" + a.id + "/image/" + strconv.Itoa(g.ID) + "?v=" + id[:16]
			} else {
				a.blocked = true
			}
		}
		a.bind([]any{g.ID, next.Cover, next.ArtChosen})
		if next.Cover == g.Cover && next.ArtChosen == g.ArtChosen && row["after"] != "" && row["after"] != nil {
			row["same"] = true
		}
		picks = append(picks, row)
		if next.Cover != g.Cover || next.ArtChosen != g.ArtChosen {
			games = append(games, next)
		}
	}
	a.preview["items"] = picks
	a.summary = m{"count": len(picks)}
	if !a.apply {
		return nil
	}
	if len(games) == 0 || a.blocked {
		return conflict
	}
	for _, skip := range a.skip {
		if !inputs[skip] {
			return invalid
		}
	}
	if e := a.rec.Apply(library.Change{Version: a.rec.Version, Games: games}); e != nil {
		return e
	}
	affected := map[int][]string{}
	for _, g := range games {
		affected[g.ID] = nil
	}
	id, e := rememberCovers(a.ctx, a.tx, a.client.owner, &a.rec, affected)
	if e != nil {
		return e
	}
	if e = updatePhotos(a.tx, a.client.owner, &a.rec.Library, photos); e != nil {
		return e
	}
	if e = storeArt(a.tx, a.client.owner, art); e != nil {
		return e
	}
	a.summary = m{"updated": len(games), "kept": len(q.Items) - len(games), "undo": id}
	return a.rec.persist(a.tx, a.client.owner)
}

func (s *Server) reviewImage(w http.ResponseWriter, r *http.Request, u user) error {
	game, e := strconv.Atoi(r.PathValue("game"))
	if e != nil {
		return invalid
	}
	var data []byte
	e = s.db.QueryRowContext(r.Context(), `SELECT i.jpeg FROM assistant_images i JOIN assistant_tasks t ON t.id=i.task
      WHERE t.owner=? AND t.id=? AND t.status='pending' AND t.expires>? AND i.connection=t.connection AND i.id=? AND i.expires>?`, u.owner, r.PathValue("id"), now(), imageRef(r.PathValue("id"), game), now()).Scan(&data)
	if e != nil {
		return e
	}
	w.Header().Set("Content-Type", "image/jpeg")
	_, e = w.Write(data)
	return e
}

// A candidate comes from the provider search, never an assistant-supplied URL.
// Stage the bytes shown to the owner; re-check ownership after the network call.
func (s *Server) uploadCandidate(w http.ResponseWriter, r *http.Request, u user) error {
	var in struct {
		Game  int    `json:"gameId"`
		Image string `json:"image,omitempty"`
	}
	if parse(r, &in) != nil {
		return invalid
	}
	ctx := r.Context()
	id := r.PathValue("id")
	var provider string
	var jpeg []byte
	save := func(tx *sql.Tx) error {
		a, state, e := s.loadTask(ctx, tx, u.owner, id)
		if e != nil {
			return e
		}
		if a.kind != "covers" || state != "pending" {
			return conflict
		}
		var pick coverPick
		var q coverBatch
		if json.Unmarshal(a.data, &q) != nil {
			return invalid
		}
		for _, p := range q.Items {
			if p.Game == in.Game {
				pick = p
			}
		}
		if pick.Candidate != "" {
			if in.Image != "" {
				return invalid
			}
			v, e := a.candidate(pick)
			if e != nil {
				return e
			}
			if provider != "" && provider != v.Cover.Image {
				return conflict
			}
			provider = v.Cover.Image
		} else if !pick.Upload || in.Image == "" {
			return invalid
		}
		if jpeg == nil {
			return nil
		}
		if e = fitUpload(tx, int64(len(jpeg)), uploadHighWater); e != nil {
			return e
		}
		var used int64
		if e = tx.QueryRow(`SELECT coalesce(sum(length(jpeg)),0) FROM assistant_images i JOIN connections c ON c.id=i.connection WHERE c.owner=? AND i.expires>?`, u.owner, now()).Scan(&used); e != nil {
			return e
		}
		if used+int64(len(jpeg)) > 32<<20 {
			return errLimit
		}
		_, e = tx.Exec(`INSERT INTO assistant_images(id,connection,game,details,expires,jpeg,task) VALUES(?,?,?,X'',?,?,?)
        ON CONFLICT(id) DO UPDATE SET jpeg=excluded.jpeg WHERE task=excluded.task AND connection=excluded.connection`, imageRef(id, pick.Game), a.client.id, pick.Game, a.until, jpeg, id)
		return e
	}
	if e := s.transaction(ctx, save); e != nil {
		return e
	}
	data := in.Image
	if provider != "" {
		raw, e := s.igdbJPEG(ctx, u.owner, provider)
		if e != nil {
			return e
		}
		data = "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(raw)
	}
	release, e := s.pictureSlot(ctx)
	if e != nil {
		return e
	}
	defer release()
	_, jpeg, e = toJPEG(data)
	if e != nil {
		return e
	}
	if e = s.transaction(ctx, save); e != nil {
		return e
	}
	respond(w, 200, m{"ready": true})
	return nil
}

func rememberCovers(ctx context.Context, tx *sql.Tx, owner string, rec *record, targets map[int][]string) (string, error) {
	id, e := rememberChanges(ctx, tx, owner, "covers", rec, targets)
	if e != nil {
		return "", e
	}
	var data []byte
	if e = tx.QueryRow("SELECT payload FROM assistant_history WHERE id=? AND owner=?", id, owner).Scan(&data); e != nil {
		return "", e
	}
	var entry undoEntry
	if json.Unmarshal(data, &entry) != nil {
		return "", invalid
	}
	for _, row := range entry.Rows {
		if row.Before == nil || row.Before.Cover == "" {
			continue
		}
		photo := strings.TrimPrefix(row.Before.Cover, "/api/v1/photos/")
		var size int64
		if e = tx.QueryRow("SELECT length(jpeg) FROM photos WHERE owner=? AND id=?", owner, photo).Scan(&size); e != nil {
			return "", e
		}
		if e = fitUpload(tx, size, uploadHighWater); e != nil {
			return "", e
		}
		if _, e = tx.Exec(`INSERT OR IGNORE INTO cover_history(history,photo,jpeg) SELECT ?,id,jpeg FROM photos WHERE owner=? AND id=?`, id, owner, photo); e != nil {
			return "", e
		}
	}
	return id, nil
}

// Only offer a cover undo if the web save changed artwork alone. A later
// game edit invalidates the undo through the normal history signature.
func coverChanges(l *library.Library, in library.Change) map[int][]string {
	if in.Remember || in.Pins != nil || in.Lists != nil || in.Bio != nil || in.Visible != nil || in.Wish != nil || in.Focus != nil || in.Alias != nil {
		return nil
	}
	ids := map[int][]string{}
	for _, g := range in.Games {
		before := l.Find(g.ID)
		if before == nil {
			return nil
		}
		if g.Cover == before.Cover && g.Art == before.Art && g.ArtChosen == before.ArtChosen {
			continue
		}
		g.Cover, g.Art, g.ArtChosen, g.Touched = before.Cover, before.Art, before.ArtChosen, before.Touched
		if string(encoded(g)) != string(encoded(before)) {
			return nil
		}
		ids[g.ID] = nil
	}
	return ids
}
