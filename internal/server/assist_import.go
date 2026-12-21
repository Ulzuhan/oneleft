package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"slices"

	"github.com/Ulzuhan/oneleft/internal/library"
	"github.com/Ulzuhan/oneleft/internal/steam"
)

// A local preview belongs to the owner. Only a separate, expiring reference
// assigned in the web session can be used by one specific assistant.
func (s *Server) attachFile(w http.ResponseWriter, r *http.Request, u user) error {
	var in struct {
		Kind   string `json:"kind"`
		Source string `json:"id"`
		Revoke bool   `json:"revoke,omitempty"`
	}
	if parse(r, &in) != nil || !among(in.Kind, "steam", "restore") || !giftID.MatchString(in.Source) {
		return invalid
	}
	client := r.PathValue("id")
	if in.Kind == "steam" {
		in.Source = hash(in.Source)
	}
	var out m
	e := s.transaction(r.Context(), func(tx *sql.Tx) error {
		var name string
		if e := tx.QueryRow("SELECT label FROM connections WHERE id=? AND owner=? AND deadline>?", client, u.owner, now()).Scan(&name); e != nil {
			return e
		}
		if in.Revoke {
			if _, e := tx.Exec("DELETE FROM assistant_files WHERE owner=? AND connection=? AND kind=? AND source=?", u.owner, client, in.Kind, in.Source); e != nil {
				return e
			}
			out = m{"revoked": true}
			return nil
		}
		q := `SELECT t.expires FROM imports t JOIN owners o ON o.owner=t.owner AND o.version=t.version WHERE t.id=? AND t.owner=? AND t.expires>?`
		if in.Kind == "restore" {
			q = `SELECT t.expires FROM restore_plans t JOIN owners o ON o.owner=t.owner AND o.version=t.version WHERE t.id=? AND t.owner=? AND t.expires>? AND NOT EXISTS(SELECT 1 FROM restore_files WHERE plan=t.id AND jpeg IS NULL)`
		}
		var until int64
		if e := tx.QueryRow(q, in.Source, u.owner, now()).Scan(&until); e != nil {
			return e
		}
		var ref string
		if e := tx.QueryRow(`INSERT INTO assistant_files(id,owner,connection,kind,source,expires) VALUES(?,?,?,?,?,?) ON CONFLICT(connection,kind,source) DO UPDATE SET expires=excluded.expires RETURNING id`, randID(), u.owner, client, in.Kind, in.Source, until).Scan(&ref); e != nil {
			return e
		}
		out = m{"fileRef": ref, "expires": until}
		return logEvent(tx, u.owner, name, "attach_"+in.Kind)
	})
	if e != nil {
		return e
	}
	respond(w, 200, out)
	return nil
}

type importStatus struct {
	Ref       string `json:"fileRef,omitempty" jsonschema:"Omit for available previews, use to inspect a Steam page or restore counts"`
	Batch     string `json:"batch,omitempty" jsonschema:"Alternatively, the batch label from propose_change"`
	Ambiguous bool   `json:"ambiguousOnly,omitempty"`
	Offset    int    `json:"offset,omitempty"`
	Limit     int    `json:"limit,omitempty"`
}
type upload struct {
	Kind, Source string
	Until        int64
}

func assigned(tx *sql.Tx, c grant, ref string) (upload, error) {
	var u upload
	e := tx.QueryRow("SELECT kind,source,expires FROM assistant_files WHERE owner=? AND connection=? AND id=? AND expires>?", c.owner, c.id, ref, now()).Scan(&u.Kind, &u.Source, &u.Until)
	return u, e
}
func steamPreview(tx *sql.Tx, owner, source string, version int) (steam.Preview, error) {
	var b []byte
	var p steam.Preview
	e := tx.QueryRow("SELECT items FROM imports WHERE owner=? AND id=? AND version=? AND expires>?", owner, source, version, now()).Scan(&b)
	if e == nil {
		e = json.Unmarshal(b, &p)
	}
	return p, e
}
func restoreScope(tx *sql.Tx, owner, id string, rec *record, h *giftShelf) (m, error) {
	var data, gifts []byte
	var files, missing int
	if e := tx.QueryRow(`SELECT collection,(SELECT shelf FROM restore_gifts WHERE plan=r.id),(SELECT count(*) FROM restore_files WHERE plan=r.id),(SELECT count(*) FROM restore_files WHERE plan=r.id AND jpeg IS NULL) FROM restore_plans r WHERE owner=? AND version=? AND id=? AND expires>?`, owner, rec.Version, id, now()).Scan(&data, &gifts, &files, &missing); e != nil {
		return nil, e
	}
	if missing != 0 {
		return nil, conflict
	}
	var next library.Library
	if json.Unmarshal(data, &next) != nil {
		return nil, invalid
	}
	incoming := *h
	if len(gifts) > 0 {
		incoming = giftShelf{}
		if json.Unmarshal(gifts, &incoming) != nil || incoming.Revision != h.Revision {
			return nil, conflict
		}
	}
	counts := func(l *library.Library, h *giftShelf) m {
		titles, copies := copyCount(l)
		return m{"titles": titles, "copies": copies, "lists": len(l.Lists), "wishes": len(l.Wish), "images": len(imageIDs(l)), "giftWishes": len(h.Wishes), "offers": len(h.Offers), "shortlists": len(h.Lists)}
	}
	return m{"before": counts(&rec.Library, h), "after": counts(&next, &incoming), "files": files}, nil
}

func (s *Server) batchStatus(ctx context.Context, c grant, q importStatus) (m, error) {
	if !library.Bounded(q.Batch, 64) || q.Ref != "" && q.Batch != "" {
		return nil, invalid
	}
	var out m
	e := s.transaction(ctx, func(tx *sql.Tx) error {
		if _, e := access(ctx, tx, c); e != nil {
			return e
		}
		entries := []any{}
		out = m{}
		switch {
		case q.Batch != "":
			rows, e := tx.Query(`SELECT p.id,p.action,p.expires,CASE WHEN p.status='pending' AND p.expires<=? THEN 'expired' WHEN p.status='pending' AND p.version!=o.version THEN 'stale' ELSE p.status END FROM proposals p JOIN owners o USING(owner) WHERE p.owner=? AND p.connection=? ORDER BY p.rowid`, now(), c.owner, c.id)
			if e != nil {
				return e
			}
			defer rows.Close()
			for rows.Next() {
				var id, state string
				var expires int64
				var input []byte
				if e = rows.Scan(&id, &input, &expires, &state); e != nil {
					return e
				}
				var v action
				if reviewable(input, &v) && v.Batch == q.Batch {
					entries = append(entries, m{"id": id, "position": v.Position, "expires": expires, "status": state, "gameId": v.GameID, "title": v.Title})
				}
			}
			if e = rows.Err(); e != nil {
				return e
			}
		case q.Ref == "":
			rows, e := tx.Query(`SELECT id,kind,expires FROM assistant_files f WHERE owner=? AND connection=? AND expires>? AND
                ((kind='steam' AND EXISTS(SELECT 1 FROM imports i JOIN owners o ON i.owner=o.owner AND i.version=o.version WHERE i.owner=f.owner AND i.id=f.source))
                OR (kind='restore' AND EXISTS(SELECT 1 FROM restore_plans p JOIN owners o ON p.owner=o.owner AND p.version=o.version WHERE p.owner=f.owner AND p.id=f.source))) ORDER BY rowid DESC`, c.owner, c.id, now())
			if e != nil {
				return e
			}
			defer rows.Close()
			for rows.Next() {
				var id, kind string
				var expires int64
				if e = rows.Scan(&id, &kind, &expires); e != nil {
					return e
				}
				entries = append(entries, m{"fileRef": id, "kind": kind, "expires": expires})
			}
			if e = rows.Err(); e != nil {
				return e
			}
		default:
			source, e := assigned(tx, c, q.Ref)
			if e != nil {
				return e
			}
			rec, e := load(ctx, tx, c.owner)
			if e != nil {
				return e
			}
			out["kind"], out["expires"] = source.Kind, source.Until
			if source.Kind == "restore" {
				h, e := readShelf(ctx, tx, c.owner)
				if e != nil {
					return e
				}
				scope, e := restoreScope(tx, c.owner, source.Source, &rec, &h)
				out["scope"] = scope
				return e
			}
			p, e := steamPreview(tx, c.owner, source.Source, rec.Version)
			if e != nil {
				return e
			}
			counts := map[string]int{}
			for _, row := range p.Rows {
				counts[row.Match]++
				if !q.Ambiguous || row.Match == "choose" {
					entries = append(entries, row)
				}
			}
			out["repeated"], out["matches"] = p.Repeated, counts
		}
		x, y, e := page(q.Offset, q.Limit, len(entries))
		if e != nil {
			return e
		}
		out["entries"], out["offset"], out["total"] = entries[x:y], x, len(entries)
		return nil
	})
	return out, e
}

type importIntent struct {
	Key     string            `json:"requestId"`
	Ref     string            `json:"fileRef"`
	Kind    string            `json:"kind" jsonschema:"steam or restore"`
	Clear   bool              `json:"includeClear,omitempty" jsonschema:"Steam only. Include all unambiguous new games, links and minutes. Leaves ambiguous rows untouched."`
	Choices []steam.Selection `json:"selected,omitempty" jsonschema:"Steam appid and target game ID from batch_status. Use target 0 to create a new game."`
}

func (s *Server) proposeImport(ctx context.Context, c grant, q importIntent) (m, error) {
	return s.prepare(ctx, c, "import", q.Key, q)
}
func (a *task) importFile() error {
	var q importIntent
	if json.Unmarshal(a.data, &q) != nil {
		return invalid
	}
	source, e := assigned(a.tx, a.client, q.Ref)
	if e != nil {
		return e
	}
	if source.Kind != q.Kind {
		return invalid
	}
	a.bind(source)
	a.until = min(a.until, source.Until)
	a.preview["operation"] = source.Kind
	owner := a.client.owner
	switch source.Kind {
	case "restore":
		if q.Clear || len(q.Choices) > 0 {
			return invalid
		}
		scope, e := restoreScope(a.tx, owner, source.Source, &a.rec, &a.shelf)
		if e != nil {
			return e
		}
		a.bind(scope)
		a.summary["scope"], a.preview["scope"] = scope, scope
		if a.apply {
			if e = applyArchive(a.ctx, a.tx, owner, source.Source, a.rec.Version); e != nil {
				return e
			}
		}
	case "steam":
		p, e := steamPreview(a.tx, owner, source.Source, a.rec.Version)
		if e != nil {
			return e
		}
		a.bind(p)
		selected := slices.Clone(q.Choices)
		picked := map[int64]int{}
		for _, item := range selected {
			picked[item.AppID] = item.Target
		}
		changes := []m{}
		rest := []steam.Item{}
		for _, row := range p.Rows {
			to, explicit := picked[row.AppID]
			if !explicit {
				if row.Match == "same" {
					continue
				}
				if !q.Clear || row.Match == "choose" {
					rest = append(rest, row.Item)
					continue
				}
				to = row.Target
				selected = append(selected, steam.Selection{AppID: row.AppID, Target: to})
			}
			v := m{"appid": row.AppID, "title": row.Name, "target": to, "mode": row.Match, "minutes": row.Playtime}
			if to != 0 {
				if t := a.rec.Find(to); t != nil {
					v["targetTitle"] = t.Name
				}
			}
			changes = append(changes, v)
		}
		var result steam.Result
		if e = applySteam(a.ctx, a.tx, owner, source.Source, selected, &result); e != nil {
			return e
		}
		a.summary["steam"], a.summary["remaining"] = result, len(rest)
		a.preview["rows"] = changes
		if a.apply && len(rest) > 0 {
			next, e := load(a.ctx, a.tx, owner)
			if e != nil {
				return e
			}
			rows, e := steam.Plan(&next.Library, rest)
			if e != nil {
				return e
			}
			// Rotate both identifiers. Old owner tabs and client proposals
			// must never apply against a re-planned remainder.
			id, ref := randID(), randID()
			if _, e = a.tx.Exec("INSERT INTO imports VALUES(?,?,?,?,?)", id, owner, next.Version, encoded(rows), source.Until); e != nil {
				return e
			}
			if _, e = a.tx.Exec("INSERT INTO assistant_files VALUES(?,?,?,?,?,?)", ref, owner, a.client.id, "steam", id, source.Until); e != nil {
				return e
			}
			a.summary["remainingRef"] = ref
		}
	default:
		return invalid
	}
	if a.apply {
		_, e = a.tx.Exec("DELETE FROM assistant_files WHERE owner=? AND source=?", owner, source.Source)
	}
	return e
}
func (s *Server) detachFile(w http.ResponseWriter, r *http.Request, u user) error {
	ref, client := r.PathValue("ref"), r.PathValue("id")
	e := s.transaction(r.Context(), func(tx *sql.Tx) error {
		if _, e := tx.Exec("DELETE FROM assistant_files WHERE owner=? AND connection=? AND id=?", u.owner, client, ref); e != nil {
			return e
		}
		_, e := tx.Exec(`UPDATE assistant_tasks SET status='cancelled',payload=NULL WHERE owner=? AND connection=? AND kind='import' AND status='pending' AND json_extract(CAST(payload AS TEXT),'$.fileRef')=?`, u.owner, client, ref)
		return e
	})
	if e != nil {
		return e
	}
	w.WriteHeader(204)
	return nil
}
