package server

import (
	"database/sql"
	"net/http"
	"slices"

	"github.com/Ulzuhan/oneleft/internal/library"
)

type batchItem struct {
	ID    string `json:"id"`
	Proof string `json:"proof"`
}
type batchDecision struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

// Only a live, exact set of add_copy rows from one connector and batch can
// share a confirmation. Every row is rechecked against the evolving collection.
func (s *Server) batch(w http.ResponseWriter, r *http.Request, u user) error {
	var input struct {
		Rows []batchItem `json:"rows"`
	}
	if parse(r, &input) != nil || len(input.Rows) < 1 || len(input.Rows) > 30 {
		return invalid
	}
	ctx := r.Context()
	decisions := []batchDecision{}
	var undo string
	count := 0
	e := s.transaction(ctx, func(tx *sql.Tx) error {
		rec, e := load(ctx, tx, u.owner)
		if e != nil {
			return e
		}
		initial := len(rec.Games)
		seen := map[string]bool{}
		targets := map[int][]string{}
		var label, connection, batch string
		applied := []action{}
		for _, item := range input.Rows {
			if item.ID == "" || seen[item.ID] || item.Proof == "" {
				return invalid
			}
			seen[item.ID] = true
			var raw []byte
			var conn, status string
			var version int
			var exp int64
			e = tx.QueryRow(`SELECT p.action,p.version,p.status,p.expires,c.id,c.label FROM proposals p
     JOIN connections c ON p.connection=c.id WHERE p.id=? AND p.owner=? AND c.owner=? AND c.deadline>? AND c.scope=?`, item.ID, u.owner, u.owner, now(), writeScope).Scan(&raw, &version, &status, &exp, &conn, &label)
			if e == sql.ErrNoRows || exp <= now() && e == nil {
				decisions = append(decisions, batchDecision{item.ID, "unavailable"})
				continue
			}
			if e != nil {
				return e
			}
			if status != "pending" {
				decisions = append(decisions, batchDecision{item.ID, status})
				continue
			}
			if version != rec.Version || reviewProof(item.ID, raw) != item.Proof {
				decisions = append(decisions, batchDecision{item.ID, "stale"})
				continue
			}
			var a action
			if !reviewable(raw, &a) || a.Op != "add_copy" || a.AllowDuplicate || a.Unsure {
				return conflict
			}
			if connection != "" && (conn != connection || a.Batch != batch) {
				return invalid
			}
			connection = conn
			batch = a.Batch
			match, _, e := identifyCopy(&rec.Library, &a)
			if e != nil || duplicate(match) || match == "review_title" || match == "format_mismatch" || match == "platform_mismatch" {
				decisions = append(decisions, batchDecision{item.ID, "review"})
				continue
			}
			if e = applyAction(&rec.Library, a); e != nil {
				return e
			}
			target := a.GameID
			if target == 0 {
				target = rec.Games[len(rec.Games)-1].ID
			}
			targets[target] = append(targets[target], item.ID)
			applied = append(applied, a)
			if _, e = tx.Exec("UPDATE proposals SET status='approved',action=X'',expires=? WHERE owner=? AND id=?", now()+86400, u.owner, item.ID); e != nil {
				return e
			}
			if _, e = tx.Exec("DELETE FROM shelf_drafts WHERE owner=? AND id=?", u.owner, item.ID); e != nil {
				return e
			}
			count++
			decisions = append(decisions, batchDecision{item.ID, "approved"})
		}
		if count == 0 {
			return nil
		}
		if undo, e = rememberChanges(ctx, tx, u.owner, "batch", &rec, targets); e != nil {
			return e
		}
		if e = rec.persist(tx, u.owner); e != nil {
			return e
		}
		if e = advanceMany(tx, u.owner, "", &rec, applied, initial); e != nil {
			return e
		}
		return logEvent(tx, u.owner, label, "approved")
	})
	if e == nil {
		respond(w, 200, m{"rows": decisions, "added": count, "undo": undo})
	}
	return e
}

// Recovering a photo draft or correcting a proposal only prepares a fresh
// review. It never approves it or lets a connector decide on behalf of a user.
func (s *Server) revise(w http.ResponseWriter, r *http.Request, u user) error {
	var in struct {
		Proof   string  `json:"proof"`
		System  string  `json:"system"`
		Edition *string `json:"edition"`
		Kind    string  `json:"kind"`
		GameID  *int    `json:"gameId"`
		Discard bool    `json:"discard"`
	}
	if parse(r, &in) != nil || in.Proof == "" {
		return invalid
	}
	ctx := r.Context()
	id := r.PathValue("id")
	e := s.transaction(ctx, func(tx *sql.Tx) error {
		var raw []byte
		var conn string
		e := tx.QueryRow(`SELECT p.action,p.connection FROM proposals p JOIN connections c ON c.id=p.connection WHERE p.owner=? AND p.id=? AND p.status='pending' AND p.expires>? AND c.owner=? AND c.scope=? AND c.deadline>?`, u.owner, id, now(), u.owner, writeScope, now()).Scan(&raw, &conn)
		if e == sql.ErrNoRows {
			e = tx.QueryRow(`SELECT d.payload,d.connection FROM shelf_drafts d JOIN connections c ON c.id=d.connection LEFT JOIN proposals p ON p.id=d.id WHERE d.owner=? AND d.id=? AND d.expires>? AND c.owner=? AND c.scope=? AND c.deadline>? AND (p.id IS NULL OR (p.status='pending' AND p.expires<=?))`, u.owner, id, now(), u.owner, writeScope, now(), now()).Scan(&raw, &conn)
		}
		if e != nil {
			return e
		}
		if reviewProof(id, raw) != in.Proof {
			return conflict
		}
		var a action
		if !reviewable(raw, &a) || a.Op != "add_copy" {
			return invalid
		}
		if in.Discard {
			if _, e = tx.Exec("DELETE FROM shelf_drafts WHERE owner=? AND id=?", u.owner, id); e != nil {
				return e
			}
			_, e = tx.Exec("UPDATE proposals SET status='rejected',action=X'',expires=? WHERE owner=? AND id=? AND status='pending'", now()+86400, u.owner, id)
			return e
		}
		var n int
		if e = tx.QueryRow("SELECT count(*) FROM proposals WHERE owner=? AND id<>? AND status='pending' AND expires>?", u.owner, id, now()).Scan(&n); e != nil {
			return e
		}
		if n >= 30 {
			return errLimit
		}
		rec, e := load(ctx, tx, u.owner)
		if e != nil {
			return e
		}
		if in.System != "" {
			a.System = in.System
		}
		if in.Edition != nil {
			a.Edition = *in.Edition
		}
		if in.Kind != "" && in.Kind != a.Kind {
			a.Kind = in.Kind
			a.Condition = ""
			a.Barcode = ""
			a.Medium = ""
			a.Language = ""
			a.Box = ""
			a.Manual = ""
			a.Seal = ""
			a.Access = ""
		}
		if in.GameID != nil {
			if *in.GameID <= 0 {
				return invalid
			}
			a.GameID = *in.GameID
			a.Source = ""
			a.Title = ""
		}
		match, _, e := identifyCopy(&rec.Library, &a)
		if e != nil {
			return e
		}
		a.AllowDuplicate = duplicate(match)
		// An old tab can never approve changed contents without the new proof.
		a.Unsure = true
		if e = applyAction(&rec.Library, a); e != nil {
			return e
		}
		payload := encoded(a)
		if _, e = tx.Exec(`INSERT INTO proposals(id,owner,connection,version,action,expires,stamp,status) VALUES(?,?,?,?,?,?,?,'pending')
   ON CONFLICT(id) DO UPDATE SET version=excluded.version,action=excluded.action,expires=excluded.expires,stamp=excluded.stamp WHERE proposals.owner=excluded.owner AND proposals.connection=excluded.connection AND proposals.status='pending'`, id, u.owner, conn, rec.Version, payload, now()+900, now()); e != nil {
			return e
		}
		_, e = tx.Exec("UPDATE shelf_drafts SET payload=? WHERE owner=? AND id=?", payload, u.owner, id)
		return e
	})
	if e == nil {
		respond(w, 200, m{"pending": !in.Discard})
	}
	return e
}

func advanceOnly(l, added *library.Library, actions []action, next *action) bool {
	return !slices.ContainsFunc(actions, func(applied action) bool { return !independent(l, added, applied, next) })
}
