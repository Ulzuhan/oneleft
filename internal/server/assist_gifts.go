package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"slices"
	"strings"

	"github.com/Ulzuhan/oneleft/internal/library"
)

type giftQuery struct {
	Section  string `json:"section,omitempty" jsonschema:"wishes, offers, drafts or shortlists. Offers and drafts require listings permission."`
	ID       string `json:"id,omitempty"`
	Wish     string `json:"wishId,omitempty"`
	Query    string `json:"query,omitempty"`
	State    string `json:"state,omitempty" jsonschema:"seen, unknown, sold, removed"`
	Reported bool   `json:"reported,omitempty"`
	Currency string `json:"currency,omitempty" jsonschema:"Set e.g. EUR to sort comparable totals. Unknown charges come last."`
	Offset   int    `json:"offset,omitempty"`
	Limit    int    `json:"limit,omitempty"`
}

func quoteTotal(q quote) *int {
	if q.Price == nil || q.Shipping == nil || q.Fees == nil {
		return nil
	}
	total := *q.Price + *q.Shipping + *q.Fees
	return &total
}
func (s *Server) giftDetails(ctx context.Context, c grant, q giftQuery) (m, error) {
	if !library.Bounded(q.Query, 120) || q.Currency != "" && !currencyPattern.MatchString(q.Currency) || !among(q.State, "", "seen", "unknown", "sold", "removed") {
		return nil, invalid
	}
	var out m
	e := s.transaction(ctx, func(tx *sql.Tx) error {
		rights, e := access(ctx, tx, c)
		if e != nil {
			return e
		}
		h, e := readShelf(ctx, tx, c.owner)
		if e != nil {
			return e
		}
		fits := func(id, title string) bool {
			return (q.ID == "" || q.ID == id) && strings.Contains(library.Normalize(title), library.Normalize(q.Query))
		}
		entries := []any{}
		switch q.Section {
		case "", "wishes":
			rec, e := load(ctx, tx, c.owner)
			if e != nil {
				return e
			}
			idx := indexGiftGames(&rec)
			art, e := artworkFor(tx, c.owner, "public")
			if e != nil {
				return e
			}
			for _, w := range h.withLegacy(&rec, c.owner) {
				if !fits(w.ID, w.Title) {
					continue
				}
				if !rights.Money {
					w.Budget = 0
					if w.Band == 0 {
						w.Currency = ""
					}
				}
				if !rights.Copies {
					w.Barcode = ""
				}
				entries = append(entries, struct {
					wish
					wishArtwork
				}{w, idx.status(w, art)})
			}
		case "shortlists":
			for _, list := range h.Lists {
				if q.ID == "" || q.ID == list.ID {
					entries = append(entries, list)
				}
			}
		case "offers", "drafts":
			if !rights.Listings {
				return errForbidden
			}
			list := h.Offers
			if q.Section == "drafts" {
				list = h.Drafts
			}
			rows, e := tx.Query("SELECT offer,stamp FROM gift_reports WHERE owner=?", c.owner)
			if e != nil {
				return e
			}
			reports := map[string]int64{}
			for rows.Next() {
				var id string
				var at int64
				if e = rows.Scan(&id, &at); e != nil {
					rows.Close()
					return e
				}
				reports[id] = at
			}
			rows.Close()
			if e = rows.Err(); e != nil {
				return e
			}
			for _, f := range list {
				if !fits(f.ID, f.Title) || q.Wish != "" && f.Wish != q.Wish || q.State != "" && f.State != q.State || q.Reported && reports[f.ID] == 0 || q.Currency != "" && f.Currency != q.Currency {
					continue
				}
				if !rights.Copies {
					f.Barcode = ""
				}
				f.Batch = ""
				total := quoteTotal(f.quote)
				entries = append(entries, m{"offer": f, "reported": reports[f.ID], "total": total, "complete": total != nil})
			}
			if q.Currency != "" {
				rank := func(v any) int {
					n := v.(m)["total"].(*int)
					if n == nil {
						return 1 << 30
					}
					return *n
				}
				slices.SortStableFunc(entries, func(x, y any) int { return rank(x) - rank(y) })
			}
		default:
			return invalid
		}
		x, y, e := page(q.Offset, q.Limit, len(entries))
		if e != nil {
			return e
		}
		out = m{"entries": entries[x:y], "total": len(entries), "offset": q.Offset, "revision": h.Revision, "budgetAccess": rights.Money}
		return nil
	})
	return out, e
}

type wishPatch struct {
	Title     *string `json:"title,omitempty"`
	Ref       *string `json:"wikidata,omitempty"`
	System    *string `json:"system,omitempty"`
	Kind      *string `json:"kind,omitempty"`
	Edition   *string `json:"edition,omitempty"`
	Region    *string `json:"region,omitempty"`
	Language  *string `json:"boxLanguage,omitempty"`
	Medium    *string `json:"medium,omitempty"`
	Box       *string `json:"box,omitempty"`
	Condition *string `json:"condition,omitempty"`
	Barcode   *string `json:"barcode,omitempty"`
	Audience  *string `json:"audience,omitempty" jsonschema:"private (default), family, public"`
	Priority  *bool   `json:"priority,omitempty"`
	Highlight *bool   `json:"highlight,omitempty" jsonschema:"Also show the star on a shared wish. Requires priority."`
	AllowUsed *bool   `json:"allowUsed,omitempty"`
	Complete  *bool   `json:"complete,omitempty"`
	Currency  *string `json:"currency,omitempty"`
	Budget    *int    `json:"budget,omitempty" jsonschema:"Private amount in hundredths, requires money permission"`
	Band      *int    `json:"band,omitempty" jsonschema:"Shared budget band from 0 (hidden) to 4"`
}

func (p wishPatch) patch(w *wish, a assistAccess) error {
	if p.Budget != nil && !a.Money || p.Barcode != nil && !a.Copies || p.Currency != nil && w.Budget > 0 && !a.Money && *p.Currency != w.Currency {
		return errForbidden
	}
	setIf(&w.Title, p.Title)
	setIf(&w.Ref, p.Ref)
	setIf(&w.Sys, p.System)
	setIf(&w.Kind, p.Kind)
	setIf(&w.Edition, p.Edition)
	setIf(&w.Region, p.Region)
	setIf(&w.Language, p.Language)
	setIf(&w.Medium, p.Medium)
	setIf(&w.Box, p.Box)
	setIf(&w.Condition, p.Condition)
	setIf(&w.Barcode, p.Barcode)
	setIf(&w.Audience, p.Audience)
	setIf(&w.Priority, p.Priority)
	setIf(&w.Highlight, p.Highlight)
	setIf(&w.AllowUsed, p.AllowUsed)
	setIf(&w.Complete, p.Complete)
	setIf(&w.Currency, p.Currency)
	setIf(&w.Budget, p.Budget)
	setIf(&w.Band, p.Band)
	return w.validate()
}

type giftIntent struct {
	Key      string     `json:"requestId"`
	Action   string     `json:"operation" jsonschema:"wish (create or patch), removeWish, removeList, offer (new or full update), accept, discard, save, review, connect, toWish"`
	ID       string     `json:"id,omitempty" jsonschema:"Wish, offer, draft or shortlist ID for edits"`
	Wish     *wishPatch `json:"wish,omitempty"`
	Offer    *finding   `json:"offer,omitempty"`
	Target   string     `json:"wishId,omitempty" jsonschema:"Wish target for offer or connect. Omit on connect to unlink privately."`
	Audience string     `json:"audience,omitempty" jsonschema:"For connect only. private, family or public."`
	State    string     `json:"state,omitempty" jsonschema:"For review only. seen, unknown, sold or removed."`
}

func (s *Server) proposeGiftEdit(ctx context.Context, c grant, q giftIntent) (m, error) {
	return s.prepare(ctx, c, "gift", q.Key, q)
}

func (a *task) gift() error {
	var q giftIntent
	if json.Unmarshal(a.data, &q) != nil || (q.Action == "wish") != (q.Wish != nil) || (q.Action == "offer") != (q.Offer != nil) || q.State != "" && q.Action != "review" || q.Audience != "" && q.Action != "connect" || q.Target != "" && !among(q.Action, "offer", "connect", "accept") {
		return invalid
	}
	owner := a.client.owner
	h := &a.shelf
	in := giftChange{Revision: h.Revision, Version: a.rec.Version, Action: q.Action, ID: q.ID, Target: q.Target, Audience: q.Audience, State: q.State}
	a.preview["operation"] = q.Action
	switch q.Action {
	case "wish", "removeWish":
		target := wish{Audience: "private"}
		if q.ID != "" {
			for _, w := range h.withLegacy(&a.rec, owner) {
				if w.ID == q.ID {
					target = w
					a.preview["before"] = w
					break
				}
			}
			if target.ID == "" {
				return errNotFound
			}
		}
		if q.Wish != nil {
			if e := q.Wish.patch(&target, a.rights); e != nil {
				return e
			}
			in.Wish = &target
		}
	case "removeList":
		for _, v := range h.Lists {
			if v.ID == q.ID {
				a.preview["before"] = v
			}
		}
	default:
		if !a.rights.Listings {
			return errForbidden
		}
		if q.Offer != nil {
			offer, e := q.Offer.input()
			if e != nil {
				return e
			}
			in.Offer = &offer
			if q.ID == "" && findListing(h.Offers, offer) >= 0 {
				return conflict
			}
		}
		if i := byOffer(h.Offers, q.ID); i >= 0 {
			a.preview["before"] = h.Offers[i]
			if in.Offer != nil {
				in.Offer.Barcode = h.Offers[i].Barcode
			}
		} else if j := byOffer(h.Drafts, q.ID); j >= 0 {
			a.preview["before"] = h.Drafts[j]
		}
		if q.Target != "" {
			a.preview["target"] = h.wishByID(q.Target)
		}
		var report int64
		if e := a.tx.QueryRow("SELECT coalesce(max(stamp),0) FROM gift_reports WHERE owner=? AND offer=?", owner, q.ID).Scan(&report); e != nil {
			return e
		}
		a.bind(report)
		a.preview["reported"] = report
	}
	// Narrowing may remove entries from a published snapshot, but can
	// never add one. Include the audiences in the user's confirmation.
	boards, e := listShowcases(a.ctx, a.tx, owner)
	if e != nil {
		return e
	}
	for _, b := range boards {
		a.bind(b)
	}
	var result m
	if e = commitGift(a.ctx, a.tx, owner, in, &result); e != nil {
		return e
	}
	id := result["id"].(string)
	next, e := readShelf(a.ctx, a.tx, owner)
	if e != nil {
		return e
	}
	if v := next.wishByID(id); v != nil {
		a.preview["after"] = *v
	}
	if i := byOffer(next.Offers, id); i >= 0 {
		v := next.Offers[i]
		a.preview["after"] = v
		if v.Wish != "" {
			a.preview["target"] = next.wishByID(v.Wish)
		}
	}
	a.summary = m{"operation": q.Action, "withdrawn": result["withdrawn"], "publicationRequired": true}
	if a.apply {
		a.summary["id"] = id
	}
	return nil
}
