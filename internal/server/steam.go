package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/Ulzuhan/oneleft/internal/steam"
)

func (s *Server) steamRoutes() {
	s.private("POST /api/v1/steam/preview", s.preview)
	s.private("POST /api/v1/steam/apply", s.importItems)
	s.private("DELETE /api/v1/steam/{id}", s.discard)
}
func (s *Server) preview(w http.ResponseWriter, r *http.Request, u user) error {
	var in struct {
		Version int          `json:"version"`
		SteamID string       `json:"steamId"`
		Games   []steam.Item `json:"games"`
	}
	if parse(r, &in) != nil {
		return invalid
	}
	ctx := r.Context()
	rec, e := load(ctx, s.db, u.owner)
	if e != nil {
		return e
	}
	if rec.Version != in.Version {
		return conflict
	}
	if in.SteamID != "" {
		if len(in.Games) != 0 || !steamID.MatchString(in.SteamID) {
			return invalid
		}
		if s.cfg.SteamKey == "" {
			return errNotFound
		}
		if !s.allowed("steam:"+u.owner, 5) {
			return errLimit
		}
		in.Games, e = s.ownedGames(ctx, in.SteamID)
		if e != nil {
			return e
		}
	}
	p, e := steam.Plan(&rec.Library, in.Games)
	if e != nil {
		return e
	}
	id := randID()
	e = s.transaction(ctx, func(tx *sql.Tx) error {
		if _, e := tx.Exec("DELETE FROM imports WHERE owner=?", u.owner); e != nil {
			return e
		}
		_, e := tx.Exec("INSERT INTO imports VALUES(?,?,?,?,?)", hash(id), u.owner, rec.Version, encoded(p), now()+900)
		return e
	})
	if e != nil {
		return e
	}
	compressed(w, r, m{"preview": p, "id": id})
	return nil
}
func (s *Server) importItems(w http.ResponseWriter, r *http.Request, u user) error {
	var in struct {
		ID       string            `json:"id"`
		Selected []steam.Selection `json:"selected"`
	}
	if parse(r, &in) != nil {
		return invalid
	}
	ctx := r.Context()
	var result steam.Result
	e := s.transaction(ctx, func(tx *sql.Tx) error {
		return applySteam(ctx, tx, u.owner, hash(in.ID), in.Selected, &result)
	})
	if e != nil {
		return e
	}
	respond(w, 200, result)
	return nil
}
func (s *Server) discard(w http.ResponseWriter, r *http.Request, u user) error {
	if _, e := s.db.ExecContext(r.Context(), "DELETE FROM imports WHERE id=? AND owner=?", hash(r.PathValue("id")), u.owner); e != nil {
		return e
	}
	w.WriteHeader(204)
	return nil
}

func applySteam(ctx context.Context, tx *sql.Tx, owner, source string, selected []steam.Selection, result *steam.Result) error {
	var ver int
	var b []byte
	if e := tx.QueryRow("DELETE FROM imports WHERE id=? AND owner=? AND expires>? RETURNING version,items", source, owner, now()).Scan(&ver, &b); e != nil {
		return e
	}
	rec, e := load(ctx, tx, owner)
	if e != nil {
		return e
	}
	if ver != rec.Version {
		return conflict
	}
	var p steam.Preview
	if e = json.Unmarshal(b, &p); e != nil {
		return e
	}
	*result, e = steam.Apply(&rec.Library, p, selected)
	if e != nil {
		return e
	}
	return rec.persist(tx, owner)
}
