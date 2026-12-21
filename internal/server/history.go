package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/Ulzuhan/oneleft/internal/catalog"
	"github.com/Ulzuhan/oneleft/internal/library"
	"net/http"
	"slices"
	"time"
)

// Only the owner can review and undo their own recent batch. No credential,
// photo bytes or external sharing permission can appear in a history entry.
type undoRow struct {
	ID        int
	Before    *library.Game
	After     string
	Member    map[string]int
	Proposals []string
}
type undoEntry struct {
	Rows []undoRow
}

func memberships(l *library.Library, id int) map[string]int {
	m := map[string]int{}
	add := func(key string, ids []int) {
		if n := slices.Index(ids, id); n >= 0 {
			m[key] = n
		}
	}
	add("pins", l.Pins)
	add("wish", l.Wish)
	for _, list := range l.Lists {
		add("list/"+list.ID, list.Games)
	}
	return m
}
func undoSignature(l *library.Library, g *library.Game) string {
	if g == nil {
		return ""
	}
	return hash(string(encoded(g)) + string(encoded(memberships(l, g.ID))))
}

func rememberChanges(ctx context.Context, tx *sql.Tx, owner, kind string, rec *record, targets map[int][]string) (string, error) {
	before, e := load(ctx, tx, owner)
	if e != nil {
		return "", e
	}
	if before.Version != rec.Version {
		return "", conflict
	}
	delta := undoEntry{}
	for id, proposals := range targets {
		after := rec.Find(id)
		if after == nil && kind != "merge" {
			return "", invalid
		}
		prior := before.Find(id)
		if prior != nil && undoSignature(&before.Library, prior) == undoSignature(&rec.Library, after) {
			continue
		}
		delta.Rows = append(delta.Rows, undoRow{ID: id, Before: prior, After: undoSignature(&rec.Library, after), Member: memberships(&before.Library, id), Proposals: proposals})
	}
	if len(delta.Rows) == 0 {
		return "", conflict
	}
	// Ordering matters for reconstructing a curated list after moving its last copy.
	slices.SortFunc(delta.Rows, func(a, b undoRow) int { return a.ID - b.ID })
	data := encoded(delta)
	if len(data) > 3<<20 {
		return "", errLimit
	}
	id := randID()
	decisions := 0
	for _, row := range delta.Rows {
		decisions += len(row.Proposals)
	}
	target := "shelf_history"
	if among(kind, "covers", "metadata") {
		target = "assistant_history"
	}
	// Use an ordering shared by both tables even when several changes
	// complete in the same second. Never interpolate client-provided names.
	if _, e = tx.Exec(`INSERT INTO `+target+`(rowid,id,owner,kind,payload,stamp,expires,titles,decisions)
    VALUES(max(coalesce((SELECT max(rowid) FROM shelf_history),0),coalesce((SELECT max(rowid) FROM assistant_history),0))+1,?,?,?,?,?,?,?,?)`, id, owner, kind, data, now(), now()+7*86400, len(delta.Rows), decisions); e != nil {
		return "", e
	}
	for _, table := range []string{"shelf_history", "assistant_history"} {
		if _, e = tx.Exec("DELETE FROM "+table+" WHERE owner=? AND id IN (SELECT id FROM review_history WHERE owner=? ORDER BY stamp DESC,seq DESC LIMIT -1 OFFSET 20)", owner, owner); e != nil {
			return "", e
		}
	}
	return id, nil
}
func readHistory(ctx context.Context, db shareReader, owner string) ([]m, error) {
	rows, e := db.QueryContext(ctx, "SELECT id,kind,stamp,titles,decisions FROM review_history WHERE owner=? AND expires>? ORDER BY stamp DESC,seq DESC LIMIT 20", owner, now())
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []m{}
	for rows.Next() {
		var id, kind string
		var stamp int64
		var count, decisions int
		if e := rows.Scan(&id, &kind, &stamp, &count, &decisions); e != nil {
			return nil, e
		}
		out = append(out, m{"id": id, "kind": kind, "at": stamp, "count": count, "decisions": decisions})
	}
	return out, rows.Err()
}
func classicHistory(items []m) []m {
	return slices.DeleteFunc(items, func(v m) bool { return v["kind"] == "covers" || v["kind"] == "metadata" })
}
func (s *Server) history(w http.ResponseWriter, r *http.Request, u user) error {
	out, e := readHistory(r.Context(), s.db, u.owner)
	if e == nil {
		if r.URL.Query().Get("review") != "4" {
			out = classicHistory(out)
		}
		respond(w, 200, m{"history": out})
	}
	return e
}
func (s *Server) undo(w http.ResponseWriter, r *http.Request, u user) error {
	var in struct {
		Version int  `json:"version"`
		Preview bool `json:"preview"`
	}
	if parse(r, &in) != nil {
		return invalid
	}
	ctx := r.Context()
	names := []string{}
	skipped := []string{}
	e := s.transaction(ctx, func(tx *sql.Tx) error {
		return undoHistory(ctx, tx, u.owner, r.PathValue("id"), in.Version, in.Preview, &names, &skipped)
	})
	if e == nil {
		respond(w, 200, m{"affected": names, "skipped": skipped})
	}
	return e
}

func (s *Server) reviewExtras(ctx context.Context, owner string, out m) error {
	h, e := readHistory(ctx, s.db, owner)
	if e != nil {
		return e
	}
	out["history"] = h
	rows, e := s.db.QueryContext(ctx, `SELECT d.id,c.label,d.payload,d.expires FROM shelf_drafts d JOIN connections c ON d.connection=c.id
 LEFT JOIN proposals p ON p.id=d.id WHERE d.owner=? AND c.owner=? AND c.deadline>? AND c.scope=? AND d.expires>?
 AND (p.id IS NULL OR (p.status='pending' AND p.expires<=?)) ORDER BY d.rowid DESC LIMIT 100`, owner, owner, now(), writeScope, now(), now())
	if e != nil {
		return e
	}
	defer rows.Close()
	draft := []m{}
	for rows.Next() {
		var id, label string
		var data []byte
		var exp int64
		if e = rows.Scan(&id, &label, &data, &exp); e != nil {
			return e
		}
		var a action
		if !reviewable(data, &a) || a.Op != "add_copy" {
			continue
		}
		info := m{"id": id, "name": label, "action": a, "proof": reviewProof(id, data), "expires": exp}
		if a.Source != "" {
			if entry, ok := catalog.ByRef(a.Source); ok {
				info["source"] = entry
			}
		}
		draft = append(draft, info)
	}
	out["drafts"] = draft
	return rows.Err()
}

func applyBulkEdits(ctx context.Context, tx *sql.Tx, owner string, rec *record, edits []library.Game) error {
	// The UI explicitly asks for history on edits. Reject changed photos, removed
	// copies or other fields that this reversible operation does not cover.
	if len(edits) == 0 || len(edits) > 100 {
		return invalid
	}
	targets := map[int][]string{}
	for _, g := range edits {
		old := rec.Find(g.ID)
		if old == nil || len(old.Copies) != len(g.Copies) {
			return invalid
		}
		for i, c := range g.Copies {
			prev := old.Copies[i]
			if prev.ID != c.ID || prev.Kind != c.Kind || prev.Photo != c.Photo || prev.Added != c.Added {
				return invalid
			}
			if c.Sys != prev.Sys || c.Edition != prev.Edition || c.Store != prev.Store {
				if old.Steam != nil && c.ID == old.Steam.CopyID {
					return conflict
				}
				if c.Sys != "sw2" && library.EditionKey(c.Edition) == "nintendo switch 2 edition" {
					return invalid
				}
				if !slices.Contains(old.Platforms, c.Sys) {
					if old.Verified || old.Source != "" {
						return invalid
					}
					old.Platforms = append(old.Platforms, c.Sys)
				}
				for j, other := range g.Copies {
					if j != i && duplicate(library.CopyMatch(c, other)) {
						return conflict
					}
				}
			}
			old.Copies[i] = c
		}
		old.Touched = time.Now().UnixMilli()
		targets[g.ID] = nil
	}
	if e := rec.Validate(); e != nil {
		return e
	}
	_, e := rememberChanges(ctx, tx, owner, "correction", rec, targets)
	return e
}

// Treat a single web correction as reversible only if it does not involve
// detaching a file, deleting a copy or changing any unrelated field.
func reversibleCorrection(l *library.Library, in library.Change) int {
	if in.Remember || len(in.Games) != 1 || in.Pins != nil || in.Lists != nil || in.Bio != nil || in.Visible != nil || in.Wish != nil || in.Focus != nil || in.Alias != nil {
		return 0
	}
	g := in.Games[0]
	old := l.Find(g.ID)
	if old == nil || len(old.Copies) != len(g.Copies) {
		return 0
	}
	n := 0
	for i, c := range g.Copies {
		prev := old.Copies[i]
		if c.ID != prev.ID || c.Photo != prev.Photo {
			return 0
		}
		if c != prev {
			n++
		}
	}
	if n != 1 {
		return 0
	}
	g.Copies = old.Copies
	g.Platforms = old.Platforms
	g.Touched = old.Touched
	if string(encoded(g)) != string(encoded(old)) {
		return 0
	}
	return g.ID
}

func undoHistory(ctx context.Context, tx *sql.Tx, owner, id string, version int, preview bool, affected, omitted *[]string) error {
	var kind string
	var data []byte

	if e := tx.QueryRow("SELECT kind,payload FROM review_history WHERE id=? AND owner=? AND expires>?", id, owner, now()).Scan(&kind, &data); e != nil {
		return e
	}
	var delta undoEntry
	if json.Unmarshal(data, &delta) != nil {
		return invalid
	}
	rec, e := load(ctx, tx, owner)
	if e != nil {
		return e
	}
	if rec.Version != version {
		return conflict
	}
	list := map[string]*[]int{"pins": &rec.Pins, "wish": &rec.Wish}
	for i := range rec.Lists {
		l := &rec.Lists[i]
		list["list/"+l.ID] = &l.Games
	}
	restore := []undoRow{}
	for _, row := range delta.Rows {
		current := rec.Find(row.ID)
		ok := (current != nil || kind == "merge" && row.Before != nil) && undoSignature(&rec.Library, current) == row.After
		for key := range row.Member {
			if list[key] == nil {
				ok = false
			}
		}
		name := "—"
		if row.Before != nil {
			name = row.Before.Name
		}
		if current != nil {
			name = current.Name
		}
		if !ok {
			*omitted = append(*omitted, name)
		} else {
			*affected = append(*affected, name)
			restore = append(restore, row)
		}
	}
	// A moved copy must be restored on both sides or neither.
	if (kind == "move" || kind == "merge") && len(*omitted) > 0 {
		return conflict
	}
	if preview {
		return nil
	}
	if len(restore) == 0 {
		return conflict
	}
	for _, row := range restore {
		if row.Before == nil {
			rec.Games = slices.DeleteFunc(rec.Games, func(g library.Game) bool { return g.ID == row.ID })
		} else {
			if original := rec.Find(row.ID); original == nil {
				rec.Games = append(rec.Games, *row.Before)
			} else {
				*original = *row.Before
			}
		}
		for _, pid := range row.Proposals {
			if _, e = tx.Exec("UPDATE proposals SET status='undone' WHERE id=? AND owner=? AND status='approved'", pid, owner); e != nil {
				return e
			}
		}
	}
	for key, ids := range list {
		old := map[int]bool{}
		for _, row := range restore {
			old[row.ID] = true
		}
		*ids = slices.DeleteFunc(*ids, func(id int) bool { return old[id] })
		slices.SortStableFunc(restore, func(a, b undoRow) int { return a.Member[key] - b.Member[key] })
		for _, row := range restore {
			if pos, found := row.Member[key]; found {
				*ids = slices.Insert(*ids, min(pos, len(*ids)), row.ID)
			}
		}
	}
	if kind == "covers" {
		if _, e = tx.Exec("INSERT OR IGNORE INTO photos(owner,id,jpeg) SELECT ?,photo,jpeg FROM cover_history WHERE history=?", owner, id); e != nil {
			return e
		}
	}
	if e = updatePhotos(tx, owner, &rec.Library, nil); e != nil {
		return e
	}
	if e = rec.persist(tx, owner); e != nil {
		return e
	}
	target := "shelf_history"
	if among(kind, "covers", "metadata") {
		target = "assistant_history"
	}
	_, e = tx.Exec("DELETE FROM "+target+" WHERE owner=? AND id=?", owner, id)
	return e
}
