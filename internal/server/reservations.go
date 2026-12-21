package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"slices"
)

type guestCommand struct {
	Action  string            `json:"action"`
	Wish    string            `json:"wish,omitempty"`
	Offer   string            `json:"offer,omitempty"`
	Browser string            `json:"browser,omitempty"`
	Secret  string            `json:"secret,omitempty"`
	Keys    map[string]string `json:"keys,omitempty"`
}
type commitment struct {
	Wish      string `json:"wish"`
	Mine      bool   `json:"mine,omitempty"`
	Purchased bool   `json:"purchased,omitempty"`
	Expires   int64  `json:"expires,omitempty"`
}

// Anonymous browsers supply random 256-bit credentials locally. The
// management link carries one credential in the fragment, never in a query.
func holdHash(owner, wishID, secret string) string {
	return hash("gift/" + owner + "/" + wishID + "/" + secret)
}
func (s *Server) guestAction(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") != s.cfg.Origin {
		bad(w, errForbidden)
		return
	}
	var in guestCommand
	if parse(r, &in) != nil || len(in.Keys) > 32 || !among(in.Action, "status", "hold", "buy", "release", "report") {
		bad(w, invalid)
		return
	}
	ctx := r.Context()
	id, owner, e := s.activeBoard(ctx, r.PathValue("id"))
	if e != nil {
		bad(w, e)
		return
	}
	if !s.allowed("guest:"+owner, 600) || in.Action != "status" && !s.allowed("hold:"+owner, 90) {
		bad(w, errLimit)
		return
	}
	var out m
	e = s.transaction(ctx, func(tx *sql.Tx) error {
		var config []byte
		if err := tx.QueryRowContext(ctx, "SELECT config FROM showcases WHERE id=? AND owner=? AND (expires=0 OR expires>?)", id, owner, now()).Scan(&config); err != nil {
			return err
		}
		var b boardInfo
		if e := json.Unmarshal(config, &b); e != nil {
			return e
		}
		if in.Action == "report" {
			if !slices.Contains(b.Links, in.Offer) {
				return errNotFound
			}
			_, err := tx.Exec("INSERT INTO gift_reports(owner,offer,stamp) VALUES(?,?,?) ON CONFLICT(owner,offer) DO NOTHING", owner, in.Offer, now())
			out = m{"received": true}
			return err
		}
		if b.Audience != "family" {
			return errNotFound
		}
		if session := s.readCookie(r, "session"); session != "" {
			var mine bool
			if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM sessions WHERE owner=? AND digest=? AND expires>?)", owner, hash(session), now()).Scan(&mine); err != nil {
				return err
			}
			if mine {
				if in.Action != "status" {
					return errForbidden
				}
				out = m{"owner": true}
				return nil
			}
		}
		var err error
		if in.Action != "status" {
			if !slices.Contains(b.Items, in.Wish) || !giftID.MatchString(in.Secret) || !giftID.MatchString(in.Browser) {
				return invalid
			}
			if err = applyHold(tx, owner, &b, &in); err != nil {
				return err
			}
			if in.Keys == nil {
				in.Keys = map[string]string{}
			}
			in.Keys[in.Wish] = in.Secret
		}
		out, err = visibleHolds(ctx, tx, owner, b.Items, in.Keys)
		return err
	})
	if e != nil {
		bad(w, e)
		return
	}
	respond(w, 200, out)
}
func applyHold(tx *sql.Tx, owner string, b *boardInfo, in *guestCommand) error {
	t := now()
	digest := holdHash(owner, in.Wish, in.Secret)
	browser := hash("browser/" + owner + "/" + in.Browser)
	var prev string
	e := tx.QueryRow("SELECT digest FROM gift_holds WHERE owner=? AND wish=? AND expires>?", owner, in.Wish, t).Scan(&prev)
	if e != nil && e != sql.ErrNoRows {
		return e
	}
	if prev != "" && prev != digest {
		return conflict
	}
	switch in.Action {
	case "hold":
		if prev != "" {
			return nil
		} // a lost response must not extend the timer
		var count int
		if e = tx.QueryRow("SELECT count(*) FROM gift_holds WHERE owner=? AND browser=? AND expires>?", owner, browser, t).Scan(&count); e != nil {
			return e
		}
		if count >= 8 {
			return errLimit
		}
		result, e := tx.Exec(`INSERT INTO gift_holds(owner,wish,board,digest,browser,purchased,expires) VALUES(?,?,?,?,?,0,?)
            ON CONFLICT(owner,wish) DO UPDATE SET board=excluded.board,digest=excluded.digest,browser=excluded.browser,purchased=0,expires=excluded.expires
            WHERE gift_holds.expires<=?`, owner, in.Wish, b.ID, digest, browser, min(b.Expires, t+48*3600), t)
		if e != nil {
			return e
		}
		if n, _ := result.RowsAffected(); n != 1 {
			return conflict
		}
	case "buy":
		if prev == "" {
			return conflict
		}
		_, e = tx.Exec("UPDATE gift_holds SET purchased=1,expires=(SELECT expires FROM showcases WHERE id=board) WHERE owner=? AND wish=? AND digest=?", owner, in.Wish, digest)
		return e
	case "release":
		_, e = tx.Exec("DELETE FROM gift_holds WHERE owner=? AND wish=? AND digest=?", owner, in.Wish, digest)
		return e
	}
	return nil
}
func visibleHolds(ctx context.Context, tx *sql.Tx, owner string, items []string, keys map[string]string) (m, error) {
	visible := map[string]bool{}
	for _, id := range items {
		visible[id] = true
	}
	rows, e := tx.QueryContext(ctx, `SELECT wish,digest,purchased,expires FROM gift_holds WHERE owner=? AND expires>?`, owner, now())
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []commitment{}
	for rows.Next() {
		var id, digest string
		var bought bool
		var until int64
		if e = rows.Scan(&id, &digest, &bought, &until); e != nil {
			return nil, e
		}
		if !visible[id] {
			continue
		}
		x := commitment{Wish: id}
		if key := keys[id]; giftID.MatchString(key) && holdHash(owner, id, key) == digest {
			x.Mine = true
			x.Expires = until
			x.Purchased = bought
		}
		out = append(out, x)
	}
	return m{"holds": out}, rows.Err()
}
