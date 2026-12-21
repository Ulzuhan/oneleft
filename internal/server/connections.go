package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"github.com/Ulzuhan/oneleft/internal/catalog"
	"github.com/Ulzuhan/oneleft/internal/library"
)

type connection struct {
	Findings bool   `json:"findings"`
	ID       string `json:"id"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Scope    string `json:"scope"`
	Local    bool   `json:"local"`
	Created  int64  `json:"created"`
	Used     int64  `json:"used"`
	Until    int64  `json:"until"`
}
type grant struct{ owner, id, label, scope, digest string }
type grantKey struct{}

func (s *Server) connectorRoutes() {
	s.oauthRoutes()
	s.assistRoutes()
	s.private("GET /api/v1/connections", s.connections)
	s.private("POST /api/v1/connections", s.createKey)
	s.private("DELETE /api/v1/connections/{id}", s.disconnect)
	s.private("POST /api/v1/proposals/{id}", s.resolve)
	s.private("POST /api/v1/proposals/{id}/revise", s.revise)
	s.private("POST /api/v1/review/batch", s.batch)
	s.private("GET /api/v1/proposals/{id}", s.decision)
	s.toolRoutes()
}

// Tabs loaded before the expanded catalogue poll the original endpoint.
// They dereference unknown hardware and cannot ask for duplicate consent.
// Keep those requests pending, unchanged, until a capable tab reviews them.
func legacyReview(a action) bool {
	switch a.System {
	case "", "sw", "ps5", "xbox", "pc", "ps4", "3ds", "cube", "gba":
		return !a.AllowDuplicate
	}
	return false
}

func (s *Server) connections(w http.ResponseWriter, r *http.Request, u user) error {
	advanced := r.URL.Query().Get("review") == "4"
	current := advanced || r.URL.Query().Get("review") == "3"
	expanded := current || r.URL.Query().Get("review") == "2"
	ctx := r.Context()
	rows, e := s.db.QueryContext(ctx, "SELECT id,label,kind,scope,client,created,used,deadline,EXISTS(SELECT 1 FROM finding_grants WHERE connection=connections.id) FROM connections WHERE owner=? AND deadline>? ORDER BY rowid DESC", u.owner, now())
	if e != nil {
		return e
	}
	cs := []connection{}
	for rows.Next() {
		var c connection
		var cl string
		if e = rows.Scan(&c.ID, &c.Name, &c.Kind, &c.Scope, &cl, &c.Created, &c.Used, &c.Until, &c.Findings); e != nil {
			rows.Close()
			return e
		}
		c.Local = cl == browserClient
		cs = append(cs, c)
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return e
	}
	rows, e = s.db.QueryContext(ctx, `SELECT p.id,c.label,p.action,p.expires,p.version!=o.version,p.connection FROM proposals p JOIN connections c ON c.id=p.connection
 JOIN owners o ON o.owner=p.owner WHERE p.owner=? AND c.owner=p.owner AND c.scope=? AND c.deadline>? AND p.expires>? AND p.status='pending' ORDER BY p.rowid DESC`, u.owner, writeScope, now(), now())
	if e != nil {
		return e
	}
	proposals := []m{}
	for rows.Next() {
		var id, name, connectionID string
		var raw []byte
		var exp int64
		var stale bool
		if e = rows.Scan(&id, &name, &raw, &exp, &stale, &connectionID); e != nil {
			rows.Close()
			return e
		}
		info := m{"id": id, "name": name, "action": json.RawMessage(raw), "expires": exp, "stale": stale}
		var a action
		if !reviewable(raw, &a) {
			// A single unreadable payload must not break the entire review feed.
			// Never return partial data as an actionable request.
			info["action"] = m{}
			info["stale"] = true
		} else if (!expanded && !legacyReview(a)) || (!current && a.rich()) {
			continue
		} else if a.Source != "" {
			if entry, ok := catalog.ByRef(a.Source); ok {
				info["source"] = entry
			} else {
				info["stale"] = true
			}
		}
		if current {
			info["proof"] = reviewProof(id, raw)
			info["connection"] = connectionID
		}
		proposals = append(proposals, info)
	}
	rows.Close()
	if e = rows.Err(); e != nil {
		return e
	}
	eventsQuery := `SELECT label,event,stamp FROM activity WHERE owner=? AND stamp>? ORDER BY rowid DESC LIMIT 15`
	if advanced {
		eventsQuery = `SELECT label,event,stamp FROM (
        SELECT rowid AS seq,label,event,stamp FROM activity WHERE owner=?1 AND stamp>?2
        UNION ALL SELECT rowid,label,event,stamp FROM assistant_activity WHERE owner=?1 AND stamp>?2
    ) ORDER BY stamp DESC,seq DESC LIMIT 15`
	}
	rows, e = s.db.QueryContext(ctx, eventsQuery, u.owner, now()-2592000)
	if e != nil {
		return e
	}
	defer rows.Close()
	events := []m{}
	for rows.Next() {
		var name, event string
		var at int64
		if e = rows.Scan(&name, &event, &at); e != nil {
			return e
		}
		if advanced || among(event, "approved", "rejected", "propose_change", "propose_gifts", "save_findings") {
			events = append(events, m{"name": name, "event": event, "at": at})
		}
	}
	if e = rows.Err(); e != nil {
		return e
	}
	out := m{"connections": cs, "proposals": proposals, "events": events}
	if current {
		rows.Close()
		if err := s.reviewExtras(ctx, u.owner, out); err != nil {
			return err
		}
	}
	if !advanced {
		if history, ok := out["history"].([]m); ok {
			out["history"] = classicHistory(history)
		}
	}
	if advanced {
		if err := s.assistQueue(ctx, u.owner, out); err != nil {
			return err
		}
	}
	respond(w, 200, out)
	return nil
}
func (s *Server) createKey(w http.ResponseWriter, r *http.Request, u user) error {
	var in struct {
		Name  string `json:"name"`
		Write bool   `json:"write"`
		Days  int    `json:"days"`
	}
	if parse(r, &in) != nil || !library.Title(in.Name, 48) || !slices.Contains([]int{1, 7, 30, 90}, in.Days) {
		return invalid
	}
	if !s.allowed("keys:"+u.owner, 12) {
		return errLimit
	}
	id, token := randID(), "kc_pat_"+randID()
	scope := readScope
	if in.Write {
		scope = writeScope
	}
	deadline := now() + int64(in.Days)*86400
	_, e := s.db.ExecContext(r.Context(), `INSERT INTO connections(id,owner,label,kind,client,scope,digest,created,expires,deadline)
 VALUES(?,?,?,'token','',?,?,?,?,?)`, id, u.owner, strings.TrimSpace(in.Name), scope, hash(token), now(), deadline, deadline)
	if e != nil {
		return e
	}
	respond(w, 201, m{"id": id, "token": token})
	return nil
}
func (s *Server) disconnect(w http.ResponseWriter, r *http.Request, u user) error {
	res, e := s.db.ExecContext(r.Context(), "DELETE FROM connections WHERE id=? AND owner=?", r.PathValue("id"), u.owner)
	if e != nil {
		return e
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return errNotFound
	}
	w.WriteHeader(204)
	return nil
}
func (s *Server) protect(next http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a := r.Header.Values("Authorization")
		reject := func() {
			// A scope on the MCP challenge overrides the published metadata in
			// standard SDKs. Let them discover both options. The consent form
			// starts at read-only and cannot expand an explicit read request.
			challenge := `Bearer resource_metadata="` + s.cfg.Origin + `/.well-known/oauth-protected-resource/mcp"`
			if r.URL.Path != "/mcp" {
				challenge += `, scope="library.read"`
			}
			w.Header().Set("WWW-Authenticate", challenge)
			bad(w, errUnauthorized)
		}
		if len(a) != 1 || len(a[0]) > 128 || !strings.HasPrefix(a[0], "Bearer ") || r.URL.RawQuery != "" {
			reject()
			return
		}
		g := grant{digest: hash(strings.TrimPrefix(a[0], "Bearer "))}
		ctx := r.Context()
		if s.db.QueryRowContext(ctx, "SELECT id,owner,label,scope FROM connections WHERE digest=? AND expires>? AND deadline>?", g.digest, now(), now()).Scan(&g.id, &g.owner, &g.label, &g.scope) != nil {
			reject()
			return
		}
		if !s.allowed("tools:"+g.id, 240) {
			bad(w, errLimit)
			return
		}
		if e := s.membership(ctx, g.owner); e != nil {
			if e == errTemporary {
				bad(w, e)
			} else {
				reject()
			}
			return
		}
		if changed, e := s.db.ExecContext(ctx, "UPDATE connections SET used=? WHERE id=? AND owner=? AND digest=? AND expires>? AND deadline>?", now(), g.id, g.owner, g.digest, now(), now()); e != nil {
			bad(w, e)
			return
		} else if n, _ := changed.RowsAffected(); n != 1 {
			reject()
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(ctx, grantKey{}, g)))
	}
}
func logEvent(tx *sql.Tx, owner, label, event string) error {
	table := "activity"
	if !among(event, "approved", "rejected", "propose_change", "propose_gifts", "save_findings") {
		table = "assistant_activity"
	}
	_, e := tx.Exec(`INSERT INTO `+table+`(rowid,owner,label,event,stamp)
        VALUES(max(coalesce((SELECT max(rowid) FROM activity),0),coalesce((SELECT max(rowid) FROM assistant_activity),0))+1,?,?,?,?)`, owner, label, event, now())
	if e != nil {
		return e
	}
	_, e = tx.Exec("DELETE FROM "+table+" WHERE owner=? AND rowid NOT IN(SELECT rowid FROM "+table+" WHERE owner=? ORDER BY rowid DESC LIMIT 200)", owner, owner)
	return e
}
