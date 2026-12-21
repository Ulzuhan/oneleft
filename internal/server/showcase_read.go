package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
)

// An owner edit may only reduce a published view. Never republish by
// projecting the current inventory in the background.
func (h *giftShelf) narrow(ctx context.Context, tx *sql.Tx, owner string) (int, error) {
	boards, e := listShowcases(ctx, tx, owner)
	if e != nil || len(boards) == 0 {
		return 0, e
	}
	wishes := map[string]*wish{}
	offers := map[string]*offer{}
	for i := range h.Wishes {
		wishes[h.Wishes[i].ID] = &h.Wishes[i]
	}
	for i := range h.Offers {
		offers[h.Offers[i].ID] = &h.Offers[i]
	}
	n := 0
	for _, b := range boards {
		if len(b.Items) == 0 {
			continue
		}
		var raw []byte
		if e = tx.QueryRow("SELECT snapshot FROM showcases WHERE id=? AND owner=?", b.ID, owner).Scan(&raw); e != nil {
			return n, e
		}
		var view showcase
		if e = json.Unmarshal(raw, &view); e != nil {
			return n, e
		}
		changed := false
		view.Wishes = slices.DeleteFunc(view.Wishes, func(old idea) bool {
			v := wishes[old.ID]
			if v == nil || v.Complete || !includes(v.Audience, b.Audience) {
				return true
			}
			cur := giftIdea(*v, b.Codes)
			// The poster is attached at publication. An unrelated shelf edit
			// must neither drop this wish nor replace its reviewed artwork.
			old.Poster = ""
			old.Offers = []publicOffer{}
			return string(encoded(old)) != string(encoded(cur))
		})
		if len(view.Wishes) != len(b.Items) {
			changed = true
		}
		for i := range view.Wishes {
			v := &view.Wishes[i]
			count := len(v.Offers)
			v.Offers = slices.DeleteFunc(v.Offers, func(old publicOffer) bool {
				f := offers[old.ID]
				return f == nil || f.Wish != v.ID || !f.Saved || !includes(f.Audience, b.Audience) || f.State != "seen" ||
					!matchesWish(wishes[v.ID], f) || string(encoded(listedOffer(*f))) != string(encoded(old))
			})
			if count != len(v.Offers) {
				changed = true
			}
		}
		if changed {
			b.Wishes = slices.DeleteFunc(b.Wishes, func(id string) bool {
				w := wishes[id]
				return w == nil || !includes(w.Audience, b.Audience) || w.Complete
			})
			if e = saveBoard(tx, owner, b, view); e != nil {
				return n, e
			}
			n++
		}
	}
	return n, nil
}
func (s *Server) activeBoard(ctx context.Context, key string) (id, owner string, err error) {
	var alias any
	if strings.HasPrefix(key, "@") && aliasRule.MatchString(key[1:]) {
		alias = key[1:]
	} else if !giftID.MatchString(key) {
		return "", "", errNotFound
	}
	err = s.db.QueryRowContext(ctx, "SELECT id,owner FROM showcases WHERE (id=? OR alias=?) AND (expires=0 OR expires>?)", key, alias, now()).Scan(&id, &owner)
	if err != nil {
		return
	}
	if err = s.membership(ctx, owner); err != nil && err != errTemporary {
		err = errNotFound
	}
	return
}
func (s *Server) readShowcase(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id, owner, e := s.activeBoard(ctx, r.PathValue("id"))
	if e != nil {
		bad(w, e)
		return
	}
	var raw []byte
	var rev string
	var stamp int64
	// Polling only returns the payload after an actual publication change.
	e = s.db.QueryRowContext(ctx, `SELECT revision,stamp,CASE WHEN revision=? THEN NULL ELSE snapshot END FROM showcases
        WHERE id=? AND owner=? AND (expires=0 OR expires>?)`, r.URL.Query().Get("known"), id, owner, now()).Scan(&rev, &stamp, &raw)
	if e != nil {
		bad(w, e)
		return
	}
	if raw == nil {
		respond(w, 200, m{"revision": rev})
		return
	}
	compressed(w, r, m{"id": id, "view": json.RawMessage(raw), "revision": rev, "published": stamp})
}

// Keep the profile shortcut separate from the private wishlist and family URLs.
func (s *Server) ownerPages(w http.ResponseWriter, r *http.Request, u user) error {
	ctx := r.Context()
	out := []m{}
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		boards, err := listShowcases(ctx, tx, u.owner)
		if err != nil {
			return err
		}
		for _, b := range boards {
			if b.Audience == "public" {
				out = append(out, m{"id": b.ID, "alias": b.Alias, "label": b.Label, "unlisted": b.Unlisted, "titles": b.Titles, "artworkTitles": b.Covers})
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	respond(w, 200, out)
	return nil
}
