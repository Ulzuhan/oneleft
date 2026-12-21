package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"

	"github.com/Ulzuhan/oneleft/internal/catalog"
	"github.com/Ulzuhan/oneleft/internal/library"
)

type showcasePlan struct {
	ID         string   `json:"id,omitempty"`
	Alias      string   `json:"alias,omitempty"`
	Label      string   `json:"label"`
	Audience   string   `json:"audience"`
	Expires    int64    `json:"expires"`
	Collection string   `json:"collection"`
	Games      []int    `json:"games,omitempty"`
	Details    bool     `json:"details,omitempty"`
	Steam      bool     `json:"steam,omitempty"`
	Codes      bool     `json:"codes,omitempty"`
	AllWishes  bool     `json:"allWishes,omitempty"`
	Wishes     []string `json:"wishes,omitempty"`
	Offers     bool     `json:"offers,omitempty"`
}

type publication struct {
	Plan     showcasePlan `json:"plan"`
	Version  int          `json:"version"`
	Revision int          `json:"revision"`
	Proof    string       `json:"proof,omitempty"`
}

type boardInfo struct {
	showcasePlan
	Version   int      `json:"version"`
	Revision  int      `json:"revision"`
	Published int64    `json:"published"`
	Items     []string `json:"items"`
	Links     []string `json:"links"`
	Owned     int      `json:"owned"`
}

// Only explicitly selected values cross the public boundary. No copy IDs, notes, free-form storefronts, photos or budgets.
type publicEdition struct {
	Title    string   `json:"title"`
	Aliases  []string `json:"aliases,omitempty"`
	Art      int      `json:"art"`
	Sys      string   `json:"sys,omitempty"`
	Kind     string   `json:"kind,omitempty"`
	Access   string   `json:"access,omitempty"`
	Steam    bool     `json:"steam,omitempty"`
	Edition  string   `json:"edition,omitempty"`
	Region   string   `json:"region,omitempty"`
	Language string   `json:"boxLanguage,omitempty"`
	Medium   string   `json:"medium,omitempty"`
	Box      string   `json:"box,omitempty"`
	Barcode  string   `json:"barcode,omitempty"`
	Pinned   bool     `json:"pinned,omitempty"`
}

type publicOffer struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	Price     *int   `json:"price,omitempty"`
	Shipping  *int   `json:"shipping,omitempty"`
	Fees      *int   `json:"fees,omitempty"`
	Currency  string `json:"currency"`
	Seen      int64  `json:"seen"`
	Condition string `json:"condition,omitempty"`
	Sys       string `json:"sys,omitempty"`
	Kind      string `json:"kind,omitempty"`
	Edition   string `json:"edition,omitempty"`
	Region    string `json:"region,omitempty"`
	Language  string `json:"boxLanguage,omitempty"`
	Medium    string `json:"medium,omitempty"`
	Box       string `json:"box,omitempty"`
}

type idea struct {
	publicEdition
	ID        string        `json:"id"`
	Highlight bool          `json:"highlight,omitempty"`
	AllowUsed bool          `json:"allowUsed,omitempty"`
	Band      int           `json:"band,omitempty"`
	Currency  string        `json:"currency,omitempty"`
	Offers    []publicOffer `json:"offers"`
}

type showcase struct {
	Name     string          `json:"name"`
	Label    string          `json:"label"`
	Audience string          `json:"audience"`
	Expires  int64           `json:"expires"`
	Owned    []publicEdition `json:"owned"`
	Wishes   []idea          `json:"wishes"`
}

func publicNames(ref, title string) []string {
	if ref == "" {
		return nil
	}
	var a []string
	for _, n := range catalog.Aliases(ref) {
		if n != title && len(n) < 300 {
			a = append(a, n)
		}
	}
	return a
}
func giftIdea(w wish, codes bool) idea {
	p := idea{ID: w.ID, Highlight: w.Priority && w.Highlight, AllowUsed: w.AllowUsed, Band: w.Band, Offers: []publicOffer{},
		publicEdition: publicEdition{Title: w.Title, Aliases: publicNames(w.Ref, w.Title), Art: w.Art, Sys: w.Sys, Kind: w.Kind, Edition: w.Edition, Region: w.Region, Language: w.Language, Medium: w.Medium, Box: w.Box}}
	if w.Band > 0 {
		p.Currency = w.Currency
	}
	if codes {
		p.Barcode = w.Barcode
	}
	return p
}
func listedOffer(f offer) publicOffer {
	return publicOffer{ID: f.ID, URL: f.URL, Price: f.Price, Shipping: f.Shipping, Fees: f.Fees, Currency: f.Currency, Seen: f.Seen,
		Condition: f.Condition, Sys: f.Sys, Kind: f.Kind, Edition: f.Edition, Region: f.Region, Language: f.Language, Medium: f.Medium, Box: f.Box}
}

var aliasRule = regexp.MustCompile(`^[a-z][a-z0-9-]{2,29}$`)

func (p *showcasePlan) valid() bool {
	p.Label = strings.TrimSpace(p.Label)
	p.Alias = strings.ToLower(strings.TrimSpace(p.Alias))
	if !library.Title(p.Label, 70) || !among(p.Collection, "none", "all", "pins", "selected") ||
		p.Collection != "selected" && len(p.Games) > 0 || len(p.Games) > 10000 || len(p.Wishes) > maxWishes ||
		p.AllWishes && len(p.Wishes) > 0 || p.ID != "" && !giftID.MatchString(p.ID) {
		return false
	}
	if p.Audience == "family" {
		return p.Alias == "" && p.Expires > now()+60 && p.Expires <= now()+366*86400
	}
	return p.Audience == "public" && p.Expires == 0 && (p.Alias == "" || aliasRule.MatchString(p.Alias) &&
		!among(p.Alias, "admin", "oneleft", "kaicorp", "support", "help", "official", "api", "login", "account"))
}
func (h *giftShelf) project(rec *record, p showcasePlan) (showcase, error) {
	view := showcase{Name: rec.Alias, Label: p.Label, Audience: p.Audience, Expires: p.Expires, Owned: []publicEdition{}, Wishes: []idea{}}
	selected := map[int]bool{}
	for _, id := range p.Games {
		selected[id] = true
	}
	pins := map[int]bool{}
	for _, id := range rec.Pins {
		pins[id] = true
	}
	seen := map[string]bool{}
	for i := range rec.Games {
		g := &rec.Games[i]
		if len(g.Copies) == 0 || p.Collection == "none" || p.Collection == "pins" && !pins[g.ID] || p.Collection == "selected" && !selected[g.ID] {
			continue
		}
		delete(selected, g.ID)
		aliases := publicNames(g.Source, g.Name)
		for _, c := range g.Copies {
			v := publicEdition{Title: g.Name, Art: g.Art, Sys: c.Sys, Kind: c.Kind, Pinned: pins[g.ID]}
			if c.Kind == "digital" {
				v.Access = c.Access
				v.Steam = p.Steam && c.Sys == "pc" && strings.EqualFold(strings.TrimSpace(c.Store), "Steam")
			}
			if p.Details {
				v.Edition = c.Edition
				v.Region = c.Region
				v.Language = c.Language
				v.Medium = c.Medium
				v.Box = c.Box
			}
			if p.Codes {
				v.Barcode = c.Barcode
			}
			k := string(encoded(v))
			if seen[k] {
				continue
			}
			seen[k] = true
			v.Aliases = aliases
			view.Owned = append(view.Owned, v)
			if len(view.Owned) > 25000 {
				return view, errLimit
			}
		}
	}
	if len(selected) > 0 {
		return view, invalid
	}
	ids := map[string]bool{}
	for _, id := range p.Wishes {
		ids[id] = true
	}
	offers := map[string][]offer{}
	if p.Offers {
		for _, f := range h.Offers {
			if f.Wish != "" && f.Saved && f.State == "seen" && includes(f.Audience, p.Audience) {
				offers[f.Wish] = append(offers[f.Wish], f)
			}
		}
	}
	for _, w := range h.Wishes {
		if (!p.AllWishes && !ids[w.ID]) || !includes(w.Audience, p.Audience) || w.Complete {
			continue
		}
		delete(ids, w.ID)
		v := giftIdea(w, p.Codes)
		for _, f := range offers[w.ID] {
			if matchesWish(&w, &f) {
				v.Offers = append(v.Offers, listedOffer(f))
			}
		}
		view.Wishes = append(view.Wishes, v)
	}
	if len(ids) != 0 || len(view.Wishes)+len(view.Owned) == 0 {
		return view, invalid
	}
	return view, nil
}
func updateBoardInfo(b *boardInfo, view showcase) {
	b.Published = now()
	b.Owned = len(view.Owned)
	b.Items = []string{}
	b.Links = []string{}
	for _, w := range view.Wishes {
		b.Items = append(b.Items, w.ID)
		for _, f := range w.Offers {
			b.Links = append(b.Links, f.ID)
		}
	}
}
func listShowcases(ctx context.Context, tx *sql.Tx, owner string) ([]boardInfo, error) {
	rows, e := tx.QueryContext(ctx, "SELECT config FROM showcases WHERE owner=? AND (expires=0 OR expires>?) ORDER BY stamp DESC", owner, now())
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []boardInfo{}
	for rows.Next() {
		var b []byte
		var cfg boardInfo
		if e = rows.Scan(&b); e != nil {
			return nil, e
		}
		if e = json.Unmarshal(b, &cfg); e != nil {
			return nil, e
		}
		out = append(out, cfg)
	}
	return out, rows.Err()
}
func saveBoard(tx *sql.Tx, owner string, b boardInfo, view showcase) error {
	updateBoardInfo(&b, view)
	data := encoded(view)
	if len(data) > 12<<20 {
		return errLimit
	}
	if e := fitUpload(tx, int64(len(data)), uploadHighWater); e != nil {
		return e
	}
	var alias any
	if b.Alias != "" {
		alias = b.Alias
	}
	result, e := tx.Exec(`INSERT INTO showcases(id,owner,audience,alias,config,snapshot,revision,stamp,expires)
        VALUES(?,?,?,?,?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET config=excluded.config,
        snapshot=excluded.snapshot,revision=excluded.revision,stamp=excluded.stamp,expires=excluded.expires
        WHERE showcases.owner=excluded.owner AND showcases.audience=excluded.audience AND showcases.alias IS excluded.alias`,
		b.ID, owner, b.Audience, alias, encoded(b), data, randID(), b.Published, b.Expires)
	if e != nil {
		return e
	}
	if n, _ := result.RowsAffected(); n != 1 {
		return conflict
	}
	if b.Audience == "family" {
		_, e = tx.Exec(`DELETE FROM gift_holds WHERE board=? AND wish NOT IN (SELECT value FROM json_each(?))`, b.ID, string(encoded(b.Items)))
	}
	return e
}
func (s *Server) publishShowcase(w http.ResponseWriter, r *http.Request, u user) error {
	var in publication
	if parse(r, &in) != nil || !in.Plan.valid() {
		return invalid
	}
	p := in.Plan
	if !s.allowed("showcase:"+u.owner, 60) {
		return errLimit
	}
	ctx := r.Context()
	var out m
	e := s.transaction(ctx, func(tx *sql.Tx) error {
		// Bind each confirmation to the exact plan, owner, versions and
		// reviewed projection. Retrying a lost response must not create
		// another public page or resurrect a revoked family link.
		var expected string
		identity := in
		identity.Proof = ""
		request := hash(string(encoded(identity)))
		if in.Proof != "" {
			var original, issued string
			err := tx.QueryRow(`SELECT request,expected,issued FROM showcase_previews WHERE owner=? AND digest=? AND expires>?`, u.owner, hash(in.Proof), now()).Scan(&original, &expected, &issued)
			if err == sql.ErrNoRows {
				return conflict
			}
			if err != nil {
				return err
			}
			if request != original {
				return conflict
			}
			if issued != "" {
				var active bool
				if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM showcases WHERE owner=? AND id=? AND (expires=0 OR expires>?))", u.owner, issued, now()).Scan(&active); err != nil {
					return err
				}
				if !active {
					return conflict
				}
				out = m{"id": issued, "alias": p.Alias}
				return nil
			}
		}
		h, e := readShelf(ctx, tx, u.owner)
		if e != nil {
			return e
		}
		rec, e := load(ctx, tx, u.owner)
		if e != nil {
			return e
		}
		if rec.Version != in.Version || in.Revision != h.Revision {
			return conflict
		}
		var revision string
		if p.ID != "" {
			var audience, alias string
			var expires int64
			if e = tx.QueryRow(`SELECT audience,coalesce(alias,''),revision,expires FROM showcases WHERE id=? AND owner=? AND (expires=0 OR expires>?)`, p.ID, u.owner, now()).Scan(&audience, &alias, &revision, &expires); e != nil {
				return e
			}
			if p.Audience != audience || p.Alias != alias || p.Expires != expires {
				return invalid
			}
		} else {
			var n int
			if e = tx.QueryRow("SELECT count(*) FROM showcases WHERE owner=? AND (expires=0 OR expires>?)", u.owner, now()).Scan(&n); e != nil {
				return e
			}
			if n >= 12 {
				return errLimit
			}
			if p.Alias != "" {
				var taken bool
				if e = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM showcase_names WHERE digest=?)", hash(p.Alias)).Scan(&taken); e != nil {
					return e
				}
				if taken {
					return conflict
				}
			}
		}
		view, e := h.project(&rec, p)
		if e != nil {
			return e
		}
		b := encoded(view)
		if len(b) > 12<<20 {
			return errLimit
		}
		proof := hash(strings.Join([]string{u.owner, revision, string(encoded(p)), string(b), string(encoded(in.Version)), string(encoded(in.Revision))}, "\n"))
		if in.Proof == "" {
			nonce := randID()
			if _, err := tx.Exec("INSERT INTO showcase_previews(digest,owner,request,expected,expires) VALUES(?,?,?,?,?)", hash(nonce), u.owner, request, proof, now()+1800); err != nil {
				return err
			}
			out = m{"preview": view, "proof": nonce}
			return nil
		}
		if proof != expected {
			return conflict
		}
		if p.ID == "" {
			p.ID = randID()
			if p.Alias != "" {
				if _, e = tx.Exec("INSERT INTO showcase_names VALUES(?)", hash(p.Alias)); e != nil {
					return e
				}
			}
		}
		info := boardInfo{showcasePlan: p, Version: in.Version, Revision: in.Revision}
		if e = saveBoard(tx, u.owner, info, view); e != nil {
			return e
		}
		if _, err := tx.Exec("UPDATE showcase_previews SET issued=? WHERE digest=? AND owner=?", p.ID, hash(in.Proof), u.owner); err != nil {
			return err
		}
		out = m{"id": p.ID, "alias": p.Alias}
		return nil
	})
	if e != nil {
		return e
	}
	compressed(w, r, out)
	return nil
}
func (s *Server) dropShowcase(w http.ResponseWriter, r *http.Request, u user) error {
	result, e := s.db.ExecContext(r.Context(), "DELETE FROM showcases WHERE id=? AND owner=?", r.PathValue("id"), u.owner)
	if e != nil {
		return e
	}
	if n, _ := result.RowsAffected(); n != 1 {
		return errNotFound
	}
	respond(w, 200, m{"revoked": true})
	return nil
}
