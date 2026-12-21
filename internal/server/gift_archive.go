package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"slices"
)

// Export personal data only. Live links, reference IDs, pending proposals,
// credentials, gifts in progress and publishing permissions never travel.
func exportGifts(h giftShelf) *giftShelf {
	if len(h.Wishes) == 0 && len(h.Offers) == 0 {
		return nil
	}
	out := &giftShelf{Wishes: slices.Clone(h.Wishes), Offers: slices.Clone(h.Offers)}
	ids := map[string]string{}
	for i := range out.Wishes {
		w := &out.Wishes[i]
		ids[w.ID] = randID()
		w.ID = ids[w.ID]
		w.Legacy = 0
		w.Audience = "private"
		w.Highlight = false
	}
	for i := range out.Offers {
		f := &out.Offers[i]
		f.ID = randID()
		f.Wish = ids[f.Wish]
		f.Audience = "private"
		f.Batch = ""
	}
	for _, l := range h.Lists {
		group := shortlist{ID: randID(), Stamp: l.Stamp}
		for _, id := range l.Wishes {
			if k := ids[id]; k != "" {
				group.Wishes = append(group.Wishes, k)
			}
		}
		if len(group.Wishes) > 0 {
			out.Lists = append(out.Lists, group)
		}
	}
	return out
}
func stageGifts(ctx context.Context, tx *sql.Tx, owner, id string, src *giftShelf, out *restoreResult) error {
	if src == nil {
		return nil
	}
	if len(src.Wishes) > maxWishes || len(src.Offers) > maxOffers || len(src.Lists) > 50 || len(src.Drafts) > 0 || len(encoded(src)) > maxShelfBytes {
		return invalid
	}
	h, err := readShelf(ctx, tx, owner)
	if err != nil {
		return err
	}
	ids := map[string]string{}
	seen := map[edition]string{}
	for _, w := range h.Wishes {
		seen[w.edition] = w.ID
	}
	for _, w := range src.Wishes {
		if w.validate() != nil || !giftID.MatchString(w.ID) || ids[w.ID] != "" || w.Legacy != 0 {
			return invalid
		}
		old := w.ID
		if k := seen[w.edition]; k != "" {
			ids[old] = k
			continue
		}
		w.ID = randID()
		w.Audience = "private"
		w.Highlight = false
		ids[old] = w.ID
		seen[w.edition] = w.ID
		h.Wishes = append(h.Wishes, w)
		out.Editions++
	}
	listings := map[string]bool{}
	for _, f := range h.Offers {
		listings[f.URL] = true
		listings[f.key()] = true
	}
	for _, f := range src.Offers {
		if f.validate() != nil || f.Stamp < 0 || f.Seen < 0 || f.Seen > f.Stamp || f.Stamp > now()+86400 || len(f.History) > 30 || f.Wish != "" && ids[f.Wish] == "" {
			return invalid
		}
		for _, q := range f.History {
			if q.validate() != nil || q.Stamp < 0 || q.Stamp > f.Stamp {
				return invalid
			}
		}
		if listings[f.URL] || listings[f.key()] {
			continue
		}
		listings[f.URL] = true
		listings[f.key()] = true
		f.ID = randID()
		f.Wish = ids[f.Wish]
		f.Audience = "private"
		f.Batch = ""
		h.Offers = append(h.Offers, f)
		out.Offers++
	}
	for _, l := range src.Lists {
		if len(l.Wishes) == 0 || len(l.Wishes) > 25 || l.Stamp < 0 || l.Stamp > now()+86400 {
			return invalid
		}
		group := shortlist{ID: randID(), Stamp: l.Stamp}
		for _, key := range l.Wishes {
			if ids[key] == "" {
				return invalid
			}
			group.Wishes = append(group.Wishes, ids[key])
		}
		if !slices.ContainsFunc(h.Lists, func(x shortlist) bool { return slices.Equal(x.Wishes, group.Wishes) }) {
			h.Lists = append(h.Lists, group)
			out.GiftLists++
		}
	}
	if out.Editions+out.Offers+out.GiftLists == 0 {
		return nil
	}
	raw := encoded(h)
	if len(raw) > maxShelfBytes || len(h.Offers) > maxOffers || len(h.Wishes) > maxWishes || len(h.Lists) > 50 {
		return errLimit
	}
	if err = fitUpload(tx, int64(len(raw)), uploadHighWater); err != nil {
		return err
	}
	_, err = tx.Exec("INSERT INTO restore_gifts(plan,shelf) VALUES(?,?)", id, raw)
	return err
}
func applyGifts(ctx context.Context, tx *sql.Tx, owner, id string) error {
	var b []byte
	e := tx.QueryRow("SELECT shelf FROM restore_gifts WHERE plan=?", id).Scan(&b)
	if e == sql.ErrNoRows {
		return nil
	}
	if e != nil {
		return e
	}
	var incoming giftShelf
	if json.Unmarshal(b, &incoming) != nil {
		return invalid
	}
	h, e := readShelf(ctx, tx, owner)
	if e != nil {
		return e
	}
	if h.Revision != incoming.Revision {
		return conflict
	}
	return incoming.save(tx, owner)
}
