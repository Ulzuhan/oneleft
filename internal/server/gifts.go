package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/Ulzuhan/oneleft/internal/catalog"
	"github.com/Ulzuhan/oneleft/internal/library"
)

// Editions are independent of inventory. A wish can outlive a listing, an
// import or a purchase of another edition. Never award a copy for a gift.
type edition struct {
	Title     string `json:"title"`
	Ref       string `json:"wikidata,omitempty"`
	Art       int    `json:"art,omitempty"`
	Sys       string `json:"sys,omitempty"`
	Kind      string `json:"kind,omitempty"`
	Edition   string `json:"edition,omitempty"`
	Region    string `json:"region,omitempty"`
	Language  string `json:"boxLanguage,omitempty"`
	Medium    string `json:"medium,omitempty"`
	Box       string `json:"box,omitempty"`
	Barcode   string `json:"barcode,omitempty"`
	Condition string `json:"condition,omitempty"`
}
type wish struct {
	edition
	ID        string `json:"id"`
	Audience  string `json:"audience"`
	Priority  bool   `json:"priority,omitempty"`
	Highlight bool   `json:"highlight,omitempty"`
	AllowUsed bool   `json:"allowUsed,omitempty"`
	Budget    int    `json:"budget,omitempty"`
	Currency  string `json:"currency,omitempty"`
	Band      int    `json:"band,omitempty"`
	Complete  bool   `json:"complete,omitempty"`
	Legacy    int    `json:"legacy,omitempty"`
}
type shortlist struct {
	ID     string   `json:"id"`
	Wishes []string `json:"wishes"`
	Stamp  int64    `json:"stamp"`
}
type giftShelf struct {
	Revision int         `json:"revision"`
	Wishes   []wish      `json:"wishes"`
	Offers   []offer     `json:"offers"`
	Drafts   []offer     `json:"drafts"`
	Lists    []shortlist `json:"lists"`
}

const maxWishes = 10000
const maxOffers = 2000
const maxDrafts = 300
const maxShelfBytes = 8 << 20

var codePattern = regexp.MustCompile(`^([0-9]{8}|[0-9]{12,14})$`)
var currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)
var giftID = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)

func among(v string, opts ...string) bool { return slices.Contains(opts, v) }
func validAudience(a string) bool         { return among(a, "private", "family", "public") }
func includes(audience, target string) bool {
	return target == "private" || audience == "public" || audience == "family" && target == "family"
}
func (e *edition) validate() error {
	e.Title = strings.TrimSpace(e.Title)
	if !library.Title(e.Title, 240) || e.Art < 0 || e.Art > 31 || e.Sys != "" && !slices.Contains(library.Systems, e.Sys) ||
		!among(e.Kind, "", "physical", "digital") || !among(e.Condition, "", "new", "mint", "good", "wear") ||
		!among(e.Box, "", "yes", "no", "na") || !among(e.Medium, "", "disc", "cartridge", "keyCard", "code", "other") ||
		e.Barcode != "" && !codePattern.MatchString(e.Barcode) ||
		e.Kind != "physical" && (e.Barcode != "" || e.Medium != "" || e.Box != "" || e.Language != "" || e.Condition != "") {
		return invalid
	}
	for value, limit := range map[*string]int{&e.Edition: 100, &e.Region: 40, &e.Language: 60} {
		*value = strings.TrimSpace(*value)
		if *value != "" && !library.Title(*value, limit) {
			return invalid
		}
	}
	if e.Ref != "" {
		if _, ok := catalog.ByRef(e.Ref); !ok {
			return invalid
		}
	}
	return nil
}
func (w *wish) validate() error {
	if e := w.edition.validate(); e != nil {
		return e
	}
	if !validAudience(w.Audience) || w.Budget < 0 || w.Budget > 99999999 || w.Band < 0 || w.Band > 4 ||
		(w.Budget != 0 || w.Band != 0 || w.Currency != "") && !currencyPattern.MatchString(w.Currency) {
		return invalid
	}
	if w.Kind == "digital" {
		w.AllowUsed = false
	}
	if !w.Priority {
		w.Highlight = false
	}
	if w.Complete {
		w.Audience = "private"
	}
	return nil
}
func gameEdition(g *library.Game) edition {
	return edition{Title: g.Name, Art: g.Art, Ref: g.Source}
}
func legacyWish(g *library.Game, owner string) wish {
	return wish{edition: gameEdition(g), ID: hash("old-wish/" + owner + "/" + string(encoded(g.ID))), Audience: "private", Legacy: g.ID}
}
func readShelf(ctx context.Context, db rower, owner string) (giftShelf, error) {
	var b []byte
	var n int
	h := giftShelf{Wishes: []wish{}, Offers: []offer{}, Drafts: []offer{}, Lists: []shortlist{}}
	err := db.QueryRowContext(ctx, "SELECT revision,shelf FROM gift_shelves WHERE owner=?", owner).Scan(&n, &b)
	if err == sql.ErrNoRows {
		return h, nil
	}
	if err != nil {
		return h, err
	}
	if err = json.Unmarshal(b, &h); err != nil {
		return h, err
	}
	h.Revision = n
	return h, nil
}
func (h *giftShelf) save(tx *sql.Tx, owner string) error {
	h.Revision++
	if len(h.Offers) > maxOffers || len(h.Drafts) > maxDrafts || len(h.Wishes) > maxWishes || len(h.Lists) > 50 {
		return errLimit
	}
	b := encoded(h)
	if len(b) > maxShelfBytes {
		return errLimit
	}
	if e := fitUpload(tx, int64(len(b)), uploadHighWater); e != nil {
		return e
	}
	_, err := tx.Exec(`INSERT INTO gift_shelves(owner,revision,shelf) VALUES (?,?,?)
        ON CONFLICT(owner) DO UPDATE SET revision=excluded.revision,shelf=excluded.shelf`, owner, h.Revision, b)
	return err
}
func (h *giftShelf) wishByID(id string) *wish {
	for i := range h.Wishes {
		if h.Wishes[i].ID == id {
			return &h.Wishes[i]
		}
	}
	return nil
}
func (h *giftShelf) withLegacy(rec *record, owner string) []wish {
	out := slices.Clone(h.Wishes)
	if len(rec.Wish) == 0 {
		return out
	}
	byID := map[int]*library.Game{}
	for i := range rec.Games {
		byID[rec.Games[i].ID] = &rec.Games[i]
	}
	seen := map[string]bool{}
	for _, w := range out {
		seen[w.ID] = true
	}
	for _, id := range rec.Wish {
		if g := byID[id]; g != nil {
			w := legacyWish(g, owner)
			if !seen[w.ID] {
				out = append(out, w)
			}
		}
	}
	return out
}

// A v1 title wish is normally cleared by the first acquisition. Keep it
// privately for the owner to resolve, even on a Steam import or MCP approval.
func (rec *record) keepWishes(tx *sql.Tx, owner string) error {
	if len(rec.originalWishes) == 0 {
		return nil
	}
	active := map[int]bool{}
	for _, id := range rec.Wish {
		active[id] = true
	}
	var added []wish
	for _, id := range rec.originalWishes {
		if active[id] {
			continue
		}
		if g := rec.Find(id); g != nil && len(g.Copies) > 0 {
			// Preserve the legacy reference while an independently published
			// v1 wishlist can still contain this title. The owner decides
			// when to withdraw it, even after a later undo or import.
			added = append(added, legacyWish(g, owner))
		}
	}
	if len(added) == 0 {
		return nil
	}
	h, e := readShelf(context.Background(), tx, owner)
	if e != nil {
		return e
	}
	seen := map[string]bool{}
	for _, w := range h.Wishes {
		seen[w.ID] = true
	}
	for _, w := range added {
		if !seen[w.ID] {
			h.Wishes = append(h.Wishes, w)
		}
	}
	return h.save(tx, owner)
}

type giftChange struct {
	Revision int         `json:"revision"`
	Version  int         `json:"version"`
	Action   string      `json:"action"`
	Wish     *wish       `json:"wish,omitempty"`
	Offer    *offerInput `json:"offer,omitempty"`
	ID       string      `json:"id,omitempty"`
	Target   string      `json:"target,omitempty"`
	Audience string      `json:"audience,omitempty"`
	State    string      `json:"state,omitempty"`
}

func (s *Server) giftRoutes() {
	s.private("GET /api/v1/gifts", s.gifts)
	s.private("GET /api/v1/showcases", s.ownerPages)
	s.private("POST /api/v1/gifts", s.changeGifts)
	s.private("POST /api/v1/showcases", s.publishShowcase)
	s.private("DELETE /api/v1/showcases/{id}", s.dropShowcase)
	s.private("POST /api/v1/showcases/{id}/linkup", s.shorten)
	s.private("POST /api/v1/connections/{id}/findings", s.grantFindings)
	s.mux.HandleFunc("GET /api/v1/showcases/{id}", s.readShowcase)
	s.mux.HandleFunc("GET /api/v1/showcases/{id}/qr", s.showcaseQR)
	s.mux.HandleFunc("POST /api/v1/showcases/{id}/guest", s.guestAction)
}

func (s *Server) gifts(w http.ResponseWriter, r *http.Request, u user) error {
	ctx := r.Context()
	var out m
	e := s.transaction(ctx, func(tx *sql.Tx) error {
		h, e := readShelf(ctx, tx, u.owner)
		if e != nil {
			return e
		}
		rec, e := load(ctx, tx, u.owner)
		if e != nil {
			return e
		}
		boards, e := listShowcases(ctx, tx, u.owner)
		if e != nil {
			return e
		}
		rows, e := tx.QueryContext(ctx, "SELECT offer,stamp FROM gift_reports WHERE owner=?", u.owner)
		if e != nil {
			return e
		}
		defer rows.Close()
		reports := map[string]int64{}
		for rows.Next() {
			var k string
			var t int64
			if e = rows.Scan(&k, &t); e != nil {
				return e
			}
			reports[k] = t
		}
		h.Wishes = h.withLegacy(&rec, u.owner)
		out = m{"version": rec.Version, "shelf": h, "gameIds": indexGiftGames(&rec).links(h), "boards": boards, "reports": reports}
		return rows.Err()
	})
	if e != nil {
		return e
	}
	compressed(w, r, out)
	return nil
}
func (s *Server) changeGifts(w http.ResponseWriter, r *http.Request, u user) error {
	var in giftChange
	if e := parse(r, &in); e != nil {
		return e
	}
	ctx := r.Context()
	var out m
	e := s.transaction(ctx, func(tx *sql.Tx) error {
		return commitGift(ctx, tx, u.owner, in, &out)
	})
	if e != nil {
		return e
	}
	respond(w, 200, out)
	return nil
}

func (h *giftShelf) editWish(ctx context.Context, tx *sql.Tx, owner string, in *giftChange) error {
	if in.Action == "wish" {
		if in.Wish == nil || in.Wish.validate() != nil {
			return invalid
		}
		in.ID = in.Wish.ID
	}
	creating := in.ID == ""
	if creating && in.Action == "removeWish" {
		return invalid
	}
	target := h.wishByID(in.ID)
	if !creating && (target == nil || target.Legacy != 0) {
		rec, e := load(ctx, tx, owner)
		if e != nil {
			return e
		}
		var prev *library.Game
		for _, w := range h.withLegacy(&rec, owner) {
			if w.ID == in.ID && w.Legacy != 0 {
				prev = &library.Game{ID: w.Legacy, Name: w.Title, Art: w.Art}
				break
			}
		}
		if prev == nil {
			return errNotFound
		}
		if slices.Contains(rec.Wish, prev.ID) {
			rec.Wish = slices.DeleteFunc(rec.Wish, func(id int) bool { return id == prev.ID })
			if e = rec.persist(tx, owner); e != nil {
				return e
			}
		}
		if e = withdrawLegacy(tx, owner, prev); e != nil {
			return e
		}
	}
	if in.Action == "removeWish" {
		h.Wishes = slices.DeleteFunc(h.Wishes, func(w wish) bool { return w.ID == in.ID })
		h.dropFromLists(in.ID)
	} else {
		if creating {
			in.ID = randID()
		}
		v := *in.Wish
		v.ID = in.ID
		v.Legacy = 0
		if !v.Complete {
			for _, other := range h.Wishes {
				if other.ID != in.ID && !other.Complete && compatible(other.edition, v.edition) && compatible(v.edition, other.edition) {
					return conflict
				}
			}
		}
		if target == nil {
			h.Wishes = append(h.Wishes, v)
		} else {
			*target = v
		}
		if v.Complete {
			h.dropFromLists(in.ID)
		}
	}
	target = h.wishByID(in.ID)
	for i := range h.Offers {
		f := &h.Offers[i]
		if f.Wish == in.ID {
			if target == nil || !sameGame(target.edition, f.edition) {
				f.Wish = ""
				f.Audience = "private"
			} else if !includes(target.Audience, f.Audience) || !compatible(target.edition, f.edition) {
				f.Audience = "private"
			}
		}
	}
	return nil
}
func (h *giftShelf) dropFromLists(id string) {
	for k := range h.Lists {
		h.Lists[k].Wishes = slices.DeleteFunc(h.Lists[k].Wishes, func(w string) bool { return w == id })
	}
	h.Lists = slices.DeleteFunc(h.Lists, func(l shortlist) bool { return len(l.Wishes) == 0 })
}

// v1 cards did not carry private identifiers. Only withdraw a clearly
// matching public title from wish snapshots on explicit owner conversion.
func withdrawLegacy(tx *sql.Tx, owner string, g *library.Game) error {
	rows, e := tx.Query("SELECT id,snapshot FROM shares WHERE owner=? AND scope='wish'", owner)
	if e != nil {
		return e
	}
	defer rows.Close()
	changes := map[string][]byte{}
	for rows.Next() {
		var id string
		var b []byte
		var p snapshot
		if e = rows.Scan(&id, &b); e != nil {
			return e
		}
		if e = json.Unmarshal(b, &p); e != nil {
			return e
		}
		n := len(p.Cards)
		p.Cards = slices.DeleteFunc(p.Cards, func(c card) bool { return c.Edition == g.ID || c.Edition == 0 && c.Title == g.Name && c.Art == g.Art })
		if len(p.Cards) != n {
			changes[id] = encoded(p)
		}
	}
	if e = rows.Err(); e != nil {
		return e
	}
	rows.Close()
	for id, b := range changes {
		if _, e = tx.Exec("UPDATE shares SET snapshot=? WHERE owner=? AND id=?", b, owner, id); e != nil {
			return e
		}
	}
	return nil
}

func commitGift(ctx context.Context, tx *sql.Tx, owner string, in giftChange, out *m) error {
	h, e := readShelf(ctx, tx, owner)
	if e != nil {
		return e
	}
	var version int
	if e = tx.QueryRow("SELECT version FROM owners WHERE owner=?", owner).Scan(&version); e != nil {
		return e
	}
	if version != in.Version || h.Revision != in.Revision {
		return conflict
	}
	switch in.Action {
	case "wish", "removeWish":
		if e = h.editWish(ctx, tx, owner, &in); e != nil {
			return e
		}
	case "removeList":
		n := len(h.Lists)
		h.Lists = slices.DeleteFunc(h.Lists, func(l shortlist) bool { return l.ID == in.ID })
		if n == len(h.Lists) {
			return errNotFound
		}
	default:
		if e = h.editOffer(tx, owner, &in); e != nil {
			return e
		}
	}
	if e = h.save(tx, owner); e != nil {
		return e
	}
	n, e := h.narrow(ctx, tx, owner)
	if e != nil {
		return e
	}
	*out = m{"revision": h.Revision, "id": in.ID, "withdrawn": n}
	return nil
}
