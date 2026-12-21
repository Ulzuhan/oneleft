package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Ulzuhan/oneleft/internal/library"
)

type link struct {
	Reference string `json:"ref"`
	Created   int64  `json:"created"`
	ID        string `json:"id"`
	Scope     string `json:"scope"`
	Label     string `json:"label"`
	Audience  string `json:"audience"`
	Invite    string `json:"invite"`
}
type shareInput struct {
	Version  int    `json:"version"`
	Scope    string `json:"scope"`
	Audience string `json:"audience"`
	Invite   string `json:"invite"`
	IDs      []int  `json:"ids"`
	Reviews  bool   `json:"reviews"`
}
type card struct {
	Poster    string `json:"poster,omitempty"`
	Art       int    `json:"art"`
	Title     string `json:"title"`
	Review    string `json:"review,omitempty"`
	ReviewKey int    `json:"reviewKey,omitempty"`
	Edition   int    `json:"edition,omitempty"`
}
type snapshot struct {
	Name     string   `json:"name"`
	Bio      string   `json:"bio"`
	Label    string   `json:"label"`
	Kind     string   `json:"kind"`
	Audience string   `json:"audience"`
	Cards    []card   `json:"cards"`
	Badges   []string `json:"badgeKeys"`
}

func (s *Server) shareRoutes() {
	s.private("POST /api/v1/shares", s.share)
	s.private("POST /api/v1/shares/{id}/refresh", s.refreshShare)
	s.private("DELETE /api/v1/shares/{id}", s.unshare)
	s.mux.HandleFunc("GET /api/v1/shares/{id}", s.readShare)
	s.mux.HandleFunc("GET /api/v1/directory", s.directory)
}

type shareReader interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func shareRef(id string) string { return hash("selection/" + id)[:22] }
func (s *Server) links(ctx context.Context, owner string) ([]link, error) {
	return readLinks(ctx, s.db, owner)
}
func readLinks(ctx context.Context, db shareReader, owner string) ([]link, error) {
	rows, err := db.QueryContext(ctx, "SELECT id,scope,label,audience,invite,created FROM shares WHERE owner=? ORDER BY rowid DESC", owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []link{}
	for rows.Next() {
		var l link
		if e := rows.Scan(&l.ID, &l.Scope, &l.Label, &l.Audience, &l.Invite, &l.Created); e != nil {
			return nil, e
		}
		l.Reference = shareRef(l.ID)
		list = append(list, l)
	}
	return list, rows.Err()
}

// The only path from the private document to a public snapshot is this
// allowlist. Never accept a prepared snapshot (or a reward claim) from a client.
func project(l *library.Library, in shareInput, art ...artwork) (snapshot, error) {
	p := snapshot{Name: l.Alias, Kind: in.Scope, Audience: in.Audience, Cards: []card{}, Badges: []string{}}
	var sys string
	ids, ok := l.Titles(in.Scope)
	if strings.HasPrefix(in.Scope, "sys-") {
		sys = strings.TrimPrefix(in.Scope, "sys-")
		if !slices.Contains(library.Systems, sys) {
			return p, invalid
		}
		ids = in.IDs
	} else if !ok || len(in.IDs) > 0 {
		return p, invalid
	}
	if in.Scope == "profile" {
		p.Bio = l.Bio
		for _, b := range l.Badges() {
			if b.Earned() && slices.Contains(l.Visible, b.Key) {
				p.Badges = append(p.Badges, b.Key)
			}
		}
	}
	for _, list := range l.Lists {
		if list.ID == in.Scope {
			p.Label = list.Label
			p.Kind = "list"
		}
	}
	if len(ids) > 5000 || len(ids) == 0 && in.Scope != "profile" {
		return p, invalid
	}
	byID := map[int]*library.Game{}
	for i := range l.Games {
		g := &l.Games[i]
		byID[g.ID] = g
	}
	for _, id := range ids {
		g := byID[id]
		if g == nil || in.Scope != "wish" && !g.Has(sys, false) {
			return p, invalid
		}
		c := card{Art: g.Art, Title: g.Name}
		if in.Audience == "public" && len(art) > 0 {
			c.Poster = art[0].forGame(g)
		}
		if g.Verified {
			c.Edition = g.ID
		}
		if in.Reviews {
			if g.Review == "@review" && slices.Contains([]int{1, 2, 3, 6, 7, 8}, g.ID) {
				c.ReviewKey = g.ID
			} else {
				c.Review = g.Review
			}
		}
		p.Cards = append(p.Cards, c)
		delete(byID, id)
	}
	return p, nil
}

var handlePattern = regexp.MustCompile(`^p_[a-zA-Z0-9_-]{16}$`)

func insertSnapshot(tx *sql.Tx, owner string, p snapshot, in shareInput) (link, error) {
	var count int
	if e := tx.QueryRow("SELECT count(*) FROM shares WHERE owner=?", owner).Scan(&count); e != nil {
		return link{}, e
	}
	if count >= 100 {
		return link{}, errLimit
	}
	out := link{ID: randID(), Scope: in.Scope, Label: p.Label, Audience: in.Audience, Invite: in.Invite, Created: now()}
	out.Reference = shareRef(out.ID)
	_, e := tx.Exec("INSERT INTO shares VALUES(?,?,?,?,?,?,?,?)", out.ID, owner, out.Audience, in.Invite, out.Scope, out.Label, encoded(p), out.Created)
	return out, e
}

func (s *Server) share(w http.ResponseWriter, r *http.Request, u user) error {
	var in shareInput
	if parse(r, &in) != nil || !slices.Contains([]string{"link", "invite", "public"}, in.Audience) || in.Audience == "invite" && (!handlePattern.MatchString(in.Invite) || in.Invite == handle(u.owner)) || in.Audience != "invite" && in.Invite != "" {
		return invalid
	}
	var out link
	ctx := r.Context()
	e := s.transaction(ctx, func(tx *sql.Tx) error {
		rec, e := load(ctx, tx, u.owner)
		if e != nil {
			return e
		}
		if rec.Version != in.Version {
			return conflict
		}
		art, e := artworkFor(tx, u.owner, in.Audience)
		if e != nil {
			return e
		}
		p, e := project(&rec.Library, in, art)
		if e != nil {
			return e
		}
		out, e = insertSnapshot(tx, u.owner, p, in)
		return e
	})
	if e != nil {
		return e
	}
	respond(w, 201, out)
	return nil
}
func (s *Server) unshare(w http.ResponseWriter, r *http.Request, u user) error {
	res, e := s.db.ExecContext(r.Context(), "DELETE FROM shares WHERE id=? AND owner=?", r.PathValue("id"), u.owner)
	if e != nil {
		return e
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return errNotFound
	}
	w.WriteHeader(204)
	return nil
}
func (s *Server) readShare(w http.ResponseWriter, r *http.Request) {
	var owner, invite, audience string
	var data []byte
	if e := s.db.QueryRowContext(r.Context(), "SELECT shares.owner,invite,audience,snapshot FROM shares JOIN owners USING(owner) WHERE id=? AND length(authorization)>0", r.PathValue("id")).Scan(&owner, &invite, &audience, &data); e != nil {
		bad(w, errNotFound)
		return
	}
	if e := s.membership(r.Context(), owner); e != nil {
		if e == errTemporary {
			bad(w, e)
		} else {
			bad(w, errNotFound)
		}
		return
	}
	if audience == "invite" || invite != "" {
		u, e := s.identity(r)
		if e != nil {
			bad(w, e)
			return
		}
		if u.owner != owner && handle(u.owner) != invite {
			bad(w, errNotFound)
			return
		}
	}
	compressed(w, r, json.RawMessage(data))
}
func (s *Server) directory(w http.ResponseWriter, r *http.Request) {
	rows, e := s.db.QueryContext(r.Context(), `SELECT owner,id,name,n,scope,label,alias,poster FROM (
 SELECT s.owner,s.id,json_extract(CAST(s.snapshot AS TEXT),'$.name') AS name,json_array_length(CAST(s.snapshot AS TEXT),'$.cards') AS n,s.scope,s.label,s.created AS stamp,'' AS alias,
 coalesce(json_extract(CAST(s.snapshot AS TEXT),'$.cards[0].poster'),'') AS poster
 FROM shares s JOIN owners o ON s.owner=o.owner WHERE s.audience='public' AND length(o.authorization)>0
 UNION ALL
 SELECT s.owner,s.id,json_extract(CAST(s.snapshot AS TEXT),'$.name'),
 COALESCE(json_extract(CAST(s.config AS TEXT),'$.titles'), (SELECT COUNT(DISTINCT json_extract(item.value,'$.title')) FROM json_each(CAST(s.snapshot AS TEXT)) section, json_each(section.value) item WHERE section.key IN ('owned','wishes'))),
 'showcase',json_extract(CAST(s.config AS TEXT),'$.label'),s.stamp,coalesce(s.alias,''),
 coalesce((SELECT json_extract(e.value,'$.poster') FROM json_each(CAST(s.snapshot AS TEXT),'$.owned') e WHERE json_extract(e.value,'$.poster') IS NOT NULL LIMIT 1),
 (SELECT json_extract(e.value,'$.poster') FROM json_each(CAST(s.snapshot AS TEXT),'$.wishes') e WHERE json_extract(e.value,'$.poster') IS NOT NULL LIMIT 1),'')
 FROM showcases s JOIN owners o ON s.owner=o.owner WHERE s.audience='public' AND length(o.authorization)>0
 AND (s.expires=0 OR s.expires>?) AND coalesce(json_extract(CAST(s.config AS TEXT),'$.unlisted'),0)=0
 ) ORDER BY stamp DESC LIMIT 100`, now())
	if e != nil {
		bad(w, e)
		return
	}
	defer rows.Close()
	type item struct {
		owner string
		view  m
	}
	list := []item{}
	for rows.Next() {
		var owner, id, name, scope, label, alias, poster string
		var n int
		if rows.Scan(&owner, &id, &name, &n, &scope, &label, &alias, &poster) != nil {
			bad(w, errTemporary)
			return
		}
		if label != "" && scope != "showcase" {
			scope = "list"
		}
		list = append(list, item{owner, m{"id": id, "name": name, "n": n, "kind": scope, "label": label, "alias": alias, "poster": poster}})
	}
	if rows.Err() != nil {
		bad(w, errTemporary)
		return
	}
	rows.Close()
	// Release the SQLite cursor before checking membership. A withdrawn
	// account must not keep publishing its name via the directory.
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	checked := map[string]error{}
	out := []m{}
	for _, row := range list {
		if _, ok := checked[row.owner]; !ok {
			checked[row.owner] = s.membership(ctx, row.owner)
		}
		switch checked[row.owner] {
		case nil:
			out = append(out, row.view)
		case errUnauthorized:
			continue
		default:
			bad(w, errTemporary)
			return
		}
	}
	respond(w, 200, out)
}

// A refresh replaces only the visible snapshot. Its audience, owner, invite,
// original scope and public URL are immutable. The confirmation is bound to
// both views, so a stale tab cannot replace a more recent publication.
func (s *Server) refreshShare(w http.ResponseWriter, r *http.Request, u user) error {
	var in struct {
		Version  int    `json:"version"`
		Reviews  bool   `json:"reviews"`
		IDs      []int  `json:"ids"`
		Revision string `json:"revision"`
	}
	if parse(r, &in) != nil {
		return invalid
	}
	id := r.PathValue("id")
	ctx := r.Context()
	var out m
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		return refreshSnapshot(ctx, tx, u.owner, id, in.Version, in.IDs, in.Reviews, in.Revision, &out)
	})
	if err != nil {
		return err
	}
	compressed(w, r, out)
	return nil
}

func refreshSnapshot(ctx context.Context, tx *sql.Tx, owner, id string, version int, ids []int, reviews bool, proof string, out *m) error {
	var old []byte
	input := shareInput{IDs: ids, Reviews: reviews, Version: version}
	if e := tx.QueryRow("SELECT audience,invite,scope,snapshot FROM shares WHERE id=? AND owner=?", id, owner).Scan(&input.Audience, &input.Invite, &input.Scope, &old); e != nil {
		return e
	}
	if input.Audience == "invite" && !handlePattern.MatchString(input.Invite) {
		return conflict
	}
	rec, e := load(ctx, tx, owner)
	if e != nil {
		return e
	}
	if rec.Version != version {
		return conflict
	}
	art, e := artworkFor(tx, owner, input.Audience)
	if e != nil {
		return e
	}
	next, e := project(&rec.Library, input, art)
	if e != nil {
		return e
	}
	raw := encoded(next)
	revision := hash("publish/" + id + "/" + hash(string(old)) + "/" + hash(string(encoded(input))) + "/" + hash(string(raw)))
	if proof == "" {
		*out = m{"revision": revision, "before": json.RawMessage(old), "after": next}
		return nil
	}
	if proof != revision {
		return conflict
	}
	_, e = tx.Exec("UPDATE shares SET label=?,snapshot=? WHERE owner=? AND id=?", next.Label, raw, owner, id)
	*out = m{"saved": true}
	return e
}
