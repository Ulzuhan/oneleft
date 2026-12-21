package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/url"
	"slices"
)

type profileQuery struct {
	Ref     string `json:"profileRef,omitempty" jsonschema:"Omit for the list. References cannot be used as family URLs."`
	Section string `json:"section,omitempty" jsonschema:"owned (default), wishes, or selection (the saved filter IDs)"`
	Item    string `json:"wishId,omitempty" jsonschema:"Optional public wish for a QR code."`
	Offset  int    `json:"offset,omitempty"`
	Limit   int    `json:"limit,omitempty"`
}

func page(offset, limit, total int) (int, int, error) {
	if offset < 0 || offset > 50000 || limit < 0 || limit > 100 {
		return 0, 0, invalid
	}
	if limit == 0 {
		limit = 25
	}
	return min(total, offset), min(total, offset+limit), nil
}
func boardRef(id string) string { return hash("profile/" + id)[:24] }
func boardByRef(ctx context.Context, tx *sql.Tx, owner, ref string) (boardInfo, showcase, string, error) {
	var b boardInfo
	var view showcase
	var revision string
	boards, e := listShowcases(ctx, tx, owner)
	if e != nil {
		return b, view, "", e
	}
	for _, item := range boards {
		if boardRef(item.ID) != ref {
			continue
		}
		var raw []byte
		e = tx.QueryRow("SELECT revision,snapshot FROM showcases WHERE owner=? AND id=?", owner, item.ID).Scan(&revision, &raw)
		if e == nil {
			e = json.Unmarshal(raw, &view)
		}
		return item, view, revision, e
	}
	return b, view, "", errNotFound
}
func (s *Server) profileURLs(id, item string) m {
	q := url.Values{"show": {id}}
	qr := s.cfg.Origin + "/api/v1/showcases/" + id + "/qr"
	if item != "" {
		q.Set("item", item)
		qr += "?item=" + url.QueryEscape(item)
	}
	return m{"url": s.cfg.Origin + "/?" + q.Encode(), "qr": qr}
}
func (s *Server) profileInfo(b boardInfo, rev string) m {
	v := m{"profileRef": boardRef(b.ID), "audience": b.Audience, "alias": b.Alias, "label": b.Label, "published": b.Published, "expires": b.Expires,
		"version": b.Version, "shelfRevision": b.Revision, "revision": rev, "directory": b.Audience == "public" && !b.Unlisted,
		"collection": b.Collection, "system": b.System, "kind": b.Kind, "allWishes": b.AllWishes, "offers": b.Offers, "details": b.Details, "codes": b.Codes, "steam": b.Steam,
		"titles": b.Titles, "artworkTitles": b.Covers, "copies": b.Owned, "wishes": len(b.Items), "listings": len(b.Links)}
	if b.Audience == "public" {
		v["public"] = s.profileURLs(b.ID, "")
	}
	return v
}
func (s *Server) profiles(ctx context.Context, c grant, in profileQuery) (m, error) {
	var out m
	e := s.transaction(ctx, func(tx *sql.Tx) error {
		rights, e := access(ctx, tx, c)
		if e != nil {
			return e
		}
		if in.Ref == "" {
			if in.Section != "" || in.Item != "" {
				return invalid
			}
			boards, e := listShowcases(ctx, tx, c.owner)
			if e != nil {
				return e
			}
			items := []m{}
			for _, b := range boards {
				items = append(items, s.profileInfo(b, b.Base))
			}
			out = m{"profiles": items}
			return nil
		}
		b, v, rev, e := boardByRef(ctx, tx, c.owner, in.Ref)
		if e != nil {
			return e
		}
		out = s.profileInfo(b, rev)
		if in.Item != "" {
			if b.Audience != "public" || !slices.Contains(b.Items, in.Item) {
				return errForbidden
			}
			out["public"] = s.profileURLs(b.ID, in.Item)
		}
		out["offset"] = in.Offset
		switch in.Section {
		case "", "owned":
			x, y, e := page(in.Offset, in.Limit, len(v.Owned))
			if e != nil {
				return e
			}
			for i := x; i < y; i++ {
				if !rights.Copies {
					v.Owned[i].Barcode = ""
				}
			}
			out["entries"] = v.Owned[x:y]
			out["total"] = len(v.Owned)
		case "wishes":
			x, y, e := page(in.Offset, in.Limit, len(v.Wishes))
			if e != nil {
				return e
			}
			for i := x; i < y; i++ {
				if !rights.Listings {
					v.Wishes[i].Offers = nil
				}
				if !rights.Copies {
					v.Wishes[i].Barcode = ""
				}
			}
			out["entries"] = v.Wishes[x:y]
			out["total"] = len(v.Wishes)
		case "selection":
			ids := []any{}
			for _, id := range b.Games {
				ids = append(ids, m{"gameId": id})
			}
			for _, id := range b.Wishes {
				ids = append(ids, m{"wishId": id})
			}
			x, y, e := page(in.Offset, in.Limit, len(ids))
			if e != nil {
				return e
			}
			out["entries"], out["total"] = ids[x:y], len(ids)
		default:
			return invalid
		}
		return nil
	})
	return out, e
}

type profilePatch struct {
	Label      string   `json:"label,omitempty"`
	Audience   string   `json:"audience,omitempty" jsonschema:"public or family. Cannot change an existing audience."`
	Alias      *string  `json:"alias,omitempty" jsonschema:"Public only. Lowercase, 3–30 characters. Changing this retires the old alias forever. The canonical URL stays the same."`
	Directory  *bool    `json:"directory,omitempty" jsonschema:"Include a public page in the directory. New proposals default to unlisted."`
	Expires    *int64   `json:"expires,omitempty" jsonschema:"Absolute Unix seconds within 366 days. Family requires expiry. Public may use zero for no expiry."`
	Collection string   `json:"collection,omitempty" jsonschema:"all, selected, pins, none"`
	Games      []int    `json:"games,omitempty" jsonschema:"Owned game IDs for selected"`
	System     *string  `json:"system,omitempty" jsonschema:"Only show copies on this platform, e.g. sw. Empty clears it."`
	Kind       *string  `json:"kind,omitempty" jsonschema:"physical, digital or empty. Applied to each copy."`
	Details    *bool    `json:"details,omitempty"`
	Steam      *bool    `json:"steam,omitempty"`
	Codes      *bool    `json:"codes,omitempty" jsonschema:"Include barcodes only by explicit owner request."`
	AllWishes  *bool    `json:"allWishes,omitempty" jsonschema:"All eligible wishes. False with no wishIds clears wishes."`
	Wishes     []string `json:"wishIds,omitempty"`
	Offers     *bool    `json:"offers,omitempty"`
}
type profileIntent struct {
	Key      string        `json:"requestId"`
	Op       string        `json:"operation" jsonschema:"create, update, refresh, withdraw or linkup. For refresh, reuse saved settings."`
	Ref      string        `json:"profileRef,omitempty"`
	Revision string        `json:"revision,omitempty" jsonschema:"Required except when creating. Copy revision from profiles, not a numeric version."`
	Plan     *profilePatch `json:"settings,omitempty" jsonschema:"For create and update only. Unspecified options are preserved on update."`
	Item     string        `json:"wishId,omitempty" jsonschema:"Optional target for linkup, public only."`
}

func setIf[T any](target *T, v *T) {
	if v != nil {
		*target = *v
	}
}
func (p profilePatch) patch(b *showcasePlan) error {
	if p.Label != "" {
		b.Label = p.Label
	}
	if p.Audience != "" {
		b.Audience = p.Audience
	}
	setIf(&b.Alias, p.Alias)
	if p.Directory != nil {
		if b.Audience != "public" {
			return invalid
		}
		b.Unlisted = !*p.Directory
	}
	setIf(&b.Expires, p.Expires)
	if p.Collection != "" {
		b.Collection = p.Collection
		if p.Collection != "selected" {
			b.Games = nil
		}
		if p.Collection == "none" {
			b.System, b.Kind = "", ""
		}
	}
	if len(p.Games) > 0 {
		b.Games = p.Games
	}
	setIf(&b.System, p.System)
	setIf(&b.Kind, p.Kind)
	setIf(&b.Details, p.Details)
	setIf(&b.Steam, p.Steam)
	setIf(&b.Codes, p.Codes)
	if p.AllWishes != nil {
		b.AllWishes = *p.AllWishes
		b.Wishes = nil
	}
	if len(p.Wishes) > 0 {
		if b.AllWishes && p.AllWishes != nil {
			return invalid
		}
		b.AllWishes, b.Wishes = false, p.Wishes
	}
	setIf(&b.Offers, p.Offers)
	return nil
}
func (s *Server) proposeProfile(ctx context.Context, c grant, q profileIntent) (m, error) {
	return s.prepare(ctx, c, "profile", q.Key, q)
}

// Compare only the projected rows. Private copy IDs have no place in a
// published snapshot, so group by title, platform and format. A hidden
// barcode or a price change updates a row without creating a new copy.
type visibleGroup struct {
	keys map[string]int
	rows map[string]int
	size int
}

func publicRows(v showcase) map[string]visibleGroup {
	groups := map[string]visibleGroup{}
	add := func(kind, key, body string) {
		g := groups[kind]
		if g.keys == nil {
			g.keys = map[string]int{}
			g.rows = map[string]int{}
		}
		if kind == "title" && g.keys[key] > 0 {
			return
		}
		g.size++
		g.keys[key]++
		g.rows[body]++
		groups[kind] = g
	}
	for _, g := range v.Owned {
		add("title", g.Title, g.Title)
		add("copy", string(encoded([3]string{g.Title, g.Sys, g.Kind})), string(encoded(g)))
	}
	for _, w := range v.Wishes {
		for _, f := range w.Offers {
			add("offer", f.ID, string(encoded(f)))
		}
		w.Offers = nil
		add("wish", w.ID, string(encoded(w)))
	}
	return groups
}
func overlapCount(a, b map[string]int) int {
	n := 0
	for k, v := range a {
		n += min(v, b[k])
	}
	return n
}
func compareViews(old, next showcase) m {
	result := m{}
	left, right := publicRows(old), publicRows(next)
	for _, kind := range []string{"title", "copy", "wish", "offer"} {
		a, b := left[kind], right[kind]
		matched := overlapCount(a.keys, b.keys)
		result[kind] = m{"added": b.size - matched, "removed": a.size - matched, "updated": matched - overlapCount(a.rows, b.rows)}
	}
	return result
}

func newlyVisibleLinks(old, next showcase) []string {
	seen := map[string]string{}
	for _, w := range old.Wishes {
		for _, f := range w.Offers {
			seen[f.ID] = f.URL
		}
	}
	var ids []string
	for _, w := range next.Wishes {
		for _, f := range w.Offers {
			if seen[f.ID] != f.URL {
				ids = append(ids, f.ID)
			}
		}
	}
	return ids
}

func (a *task) profile() error {
	var q profileIntent
	if json.Unmarshal(a.data, &q) != nil || (q.Op != "linkup" && q.Item != "") || (q.Plan != nil) != among(q.Op, "create", "update") {
		return invalid
	}
	b := boardInfo{showcasePlan: showcasePlan{Collection: "none", Unlisted: true}}
	owner := a.client.owner
	var old, next showcase
	var rev string
	var e error
	if q.Op == "create" {
		if q.Ref != "" || q.Revision != "" {
			return invalid
		}
	} else {
		b, old, rev, e = boardByRef(a.ctx, a.tx, owner, q.Ref)
		if e != nil {
			return e
		}
		if q.Revision != rev {
			return conflict
		}
		a.bind(rev)
		a.preview["previous"] = b.showcasePlan
		if b.Audience == "public" {
			a.preview["url"] = a.server.profileURLs(b.ID, "")["url"]
		}
	}
	a.preview["operation"] = q.Op
	switch q.Op {
	case "linkup":
		if b.Audience != "public" || q.Item != "" && !slices.Contains(b.Items, q.Item) {
			return errForbidden
		}
		a.preview["linkUp"] = a.server.profileURLs(b.ID, q.Item)["url"]
		a.summary = m{"service": "LinkUp", "public": true}
		return nil
	case "withdraw":
		if a.apply {
			if _, e = a.tx.Exec("DELETE FROM showcases WHERE id=? AND owner=?", b.ID, owner); e != nil {
				return e
			}
		}
	case "create", "update", "refresh":
		p := b.showcasePlan
		if q.Plan != nil {
			if e = q.Plan.patch(&p); e != nil {
				return e
			}
			if q.Plan.Codes != nil && *q.Plan.Codes && !a.rights.Copies {
				return errForbidden
			}
		}
		if !p.valid() {
			return invalid
		}
		if _, e = checkPlan(a.tx, owner, p); e != nil {
			return e
		}
		art, err := artworkFor(a.tx, owner, p.Audience)
		if err != nil {
			return err
		}
		next, e = a.shelf.project(&a.rec, p, art)
		if e != nil {
			return e
		}
		if len(encoded(next)) > 12<<20 {
			return errLimit
		}
		a.bind(next)
		a.preview["plan"], a.preview["view"] = p, next
		if a.apply {
			if e = storePlan(a.tx, owner, &p, a.rec.Version, a.shelf.Revision, next); e != nil {
				return e
			}
			a.summary["profileRef"] = boardRef(p.ID)
			if p.Audience == "public" {
				a.summary["public"] = a.server.profileURLs(p.ID, "")
			}
		}
	default:
		return invalid
	}
	if ids := newlyVisibleLinks(old, next); len(ids) > 0 {
		a.preview["newLinks"] = ids
	}
	a.summary["changes"] = compareViews(old, next)
	a.summary["stable"] = q.Op == "update" || q.Op == "refresh"
	a.summary["operation"] = q.Op
	return nil
}
