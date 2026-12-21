package server

import (
	"database/sql"
	"net"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/Ulzuhan/oneleft/internal/catalog"
	"github.com/Ulzuhan/oneleft/internal/library"
)

// Amounts are integer hundredths. Missing charges are unknown, never zero.
type quote struct {
	Price    *int   `json:"price,omitempty" jsonschema:"Observed item price in hundredths of the currency. Omit if unknown."`
	Shipping *int   `json:"shipping,omitempty" jsonschema:"In hundredths. Only set to 0 if shipping is confirmed free."`
	Fees     *int   `json:"fees,omitempty" jsonschema:"Other required charges in hundredths. Omit if unknown."`
	Currency string `json:"currency" jsonschema:"Three uppercase letters such as EUR."`
	State    string `json:"state" jsonschema:"seen, unknown (login required or transient problem), sold, removed"`
}
type offerInput struct {
	edition
	quote
	URL       string `json:"url" jsonschema:"Direct public https listing URL, no cookies, tokens, private location, tracking, seller contact or search pages."`
	Listing   string `json:"listing,omitempty" jsonschema:"Public listing ID only, if known."`
	Uncertain bool   `json:"uncertain,omitempty" jsonschema:"True when title, format, edition or seller identity needs a human check."`
}
type observation struct {
	quote
	Stamp int64 `json:"stamp"`
}
type offer struct {
	offerInput
	ID       string        `json:"id"`
	Wish     string        `json:"wish,omitempty"`
	Audience string        `json:"audience"`
	Saved    bool          `json:"saved"`
	Stamp    int64         `json:"stamp"`
	Seen     int64         `json:"seen,omitempty"`
	History  []observation `json:"history,omitempty"`
	Batch    string        `json:"batch,omitempty"`
}

var hostName = regexp.MustCompile(`^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,32}$`)
var listingID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,80}$`)
var privatePath = regexp.MustCompile(`(?i)(^|[/;?&#=])(login|auth|oauth|callback|session|sessionid|token|access_token|secret|reset|credentials|private|invite|cart|checkout|account|messages|inbox|share|search|redirect|out|goto|url|proxy|location|password|key)([/;?&#=]|$)`)
var fbID = regexp.MustCompile(`^/marketplace/item/([0-9]{1,32})/?$`)
var carousellID = regexp.MustCompile(`^/p/(?:[^/]*-)?([0-9]{5,24})/?$`)

// No listing URL is ever fetched by the service. Drop fragments and query
// tracking before storing anything. Never shorten a seller's outgoing link.
func cleanListing(raw string) (string, string, error) {
	if len(raw) > 2048 || !library.Title(raw, 2048) || strings.ContainsAny(raw, "\\\r\n\t") {
		return "", "", invalid
	}
	u, e := url.Parse(strings.TrimSpace(raw))
	if e != nil || u.Scheme != "https" || u.Opaque != "" || u.User != nil || u.Port() != "" || u.Host != u.Hostname() {
		return "", "", invalid
	}
	host := strings.ToLower(u.Hostname())
	if !hostName.MatchString(host) || net.ParseIP(host) != nil || len(host) > 253 || strings.ContainsAny(u.Path, "\\;@?#\r\n\t") ||
		strings.HasPrefix(u.Path, "//") || strings.Contains(u.Path, "..") || privatePath.MatchString(u.Path) {
		return "", "", invalid
	}
	for _, domain := range []string{"localhost", "local", "internal", "invalid", "test", "home.arpa", "kaicorplabs.com", "bit.ly", "tinyurl.com", "t.co", "fb.me", "l.facebook.com"} {
		if host == domain || strings.HasSuffix(host, "."+domain) {
			return "", "", invalid
		}
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return "", "", invalid
	}
	keep := url.Values{}
	for key, vs := range q {
		if among(key, "id", "item", "item_id", "product", "productId", "sku", "variant", "listing_id") {
			if len(vs) != 1 || !listingID.MatchString(vs[0]) {
				return "", "", invalid
			}
			keep.Set(key, vs[0])
		}
	}
	if strings.Trim(u.Path, "/") == "" && len(keep) == 0 {
		return "", "", invalid
	}
	u.Host = host
	u.Fragment = ""
	u.RawFragment = ""
	u.RawQuery = keep.Encode()
	u.ForceQuery = false
	u.RawPath = ""
	id := ""
	if host == "facebook.com" || strings.HasSuffix(host, ".facebook.com") {
		m := fbID.FindStringSubmatch(u.Path)
		if m == nil {
			return "", "", invalid
		}
		id = m[1]
		u.Host = "www.facebook.com"
		u.Path = "/marketplace/item/" + id + "/"
		u.RawQuery = ""
	}
	if strings.HasPrefix(strings.TrimPrefix(host, "www."), "carousell.") {
		if m := carousellID.FindStringSubmatch(u.Path); m != nil {
			id = m[1]
			u.RawQuery = ""
		}
	}
	if len(u.String()) > 1024 {
		return "", "", invalid
	}
	return u.String(), id, nil
}
func (v *quote) validate() error {
	if !currencyPattern.MatchString(v.Currency) || !among(v.State, "seen", "sold", "removed", "unknown") {
		return invalid
	}
	for _, n := range []*int{v.Price, v.Shipping, v.Fees} {
		if n != nil && (*n < 0 || *n > 99999999) {
			return invalid
		}
	}
	return nil
}
func (f *offerInput) validate() error {
	if f.edition.validate() != nil || f.quote.validate() != nil || (f.Listing != "" && !listingID.MatchString(f.Listing)) {
		return invalid
	}
	u, id, e := cleanListing(f.URL)
	if e != nil {
		return e
	}
	if id != "" {
		if f.Listing != "" && f.Listing != id {
			return invalid
		}
		f.Listing = id
	}
	f.URL = u
	return nil
}
func (f offerInput) key() string {
	if f.Listing != "" {
		u, _ := url.Parse(f.URL)
		if u != nil {
			return strings.TrimPrefix(u.Host, "www.") + "/" + f.Listing
		}
	}
	return strings.TrimSuffix(f.URL, "/")
}

func sameGame(a, b edition) bool {
	if a.Ref != "" && b.Ref != "" {
		return a.Ref == b.Ref
	}
	x, y := catalog.TitleKey(a.Title), catalog.TitleKey(b.Title)
	return x != "" && x == y || catalog.Matches(a.Ref, y, true) || catalog.Matches(b.Ref, x, true)
}

// A narrower wish cannot be advertised with an incomplete or incompatible
// listing. The owner can still save that listing to review in private.
func compatible(w, f edition) bool {
	if !sameGame(w, f) {
		return false
	}
	match := func(a, b string) bool { return a == "" || strings.EqualFold(a, b) }
	return match(w.Sys, f.Sys) && match(w.Kind, f.Kind) && match(w.Edition, f.Edition) && match(w.Region, f.Region) &&
		match(w.Language, f.Language) && match(w.Medium, f.Medium) && match(w.Box, f.Box) && match(w.Barcode, f.Barcode) && match(w.Condition, f.Condition)
}
func matchesWish(w *wish, f *offer) bool {
	return w != nil && !w.Complete && !f.Uncertain && compatible(w.edition, f.edition) &&
		(w.AllowUsed || w.Kind != "physical" || f.Condition == "new")
}
func findListing(list []offer, f offerInput) int {
	key := f.key()
	return slices.IndexFunc(list, func(a offer) bool { return a.URL == f.URL || a.key() == key })
}
func byOffer(list []offer, id string) int {
	return slices.IndexFunc(list, func(f offer) bool { return f.ID == id })
}
func (f *offer) observe(in offerInput, batch string) {
	t := now()
	if f.ID == "" {
		f.ID = randID()
		f.Audience = "private"
	}
	if in.State == "seen" {
		f.Seen = t
	}
	f.offerInput = in
	f.Batch = batch
	f.Stamp = t
	f.History = append(f.History, observation{in.quote, t})
	if len(f.History) > 30 {
		f.History = slices.Clone(f.History[len(f.History)-30:])
	}
	if in.State != "seen" || in.Uncertain {
		f.Audience = "private"
	}
}
func (h *giftShelf) editOffer(tx *sql.Tx, owner string, in *giftChange) error {
	i := byOffer(h.Offers, in.ID)
	j := byOffer(h.Drafts, in.ID)
	if in.Action == "discard" {
		if j >= 0 {
			h.Drafts = slices.Delete(h.Drafts, j, j+1)
		} else if i >= 0 {
			h.Offers = slices.Delete(h.Offers, i, i+1)
		} else {
			return errNotFound
		}
	} else if in.Action == "offer" || in.Action == "accept" {
		if in.Action == "accept" {
			if j < 0 {
				return errNotFound
			}
			draft := h.Drafts[j]
			h.Drafts = slices.Delete(h.Drafts, j, j+1)
			in.Offer = &draft.offerInput
			in.ID = ""
		}
		if in.Offer == nil || in.Offer.validate() != nil {
			return invalid
		}
		existing := findListing(h.Offers, *in.Offer)
		if in.ID != "" && (i < 0 || existing >= 0 && existing != i) {
			return conflict
		}
		if i < 0 {
			i = existing
		}
		if i < 0 {
			h.Offers = append(h.Offers, offer{})
			i = len(h.Offers) - 1
		}
		f := &h.Offers[i]
		if f.ID != "" && (f.edition != in.Offer.edition || f.URL != in.Offer.URL || f.Listing != in.Offer.Listing) {
			f.Audience = "private"
			f.Wish = ""
			f.Seen = 0
		}
		f.observe(*in.Offer, "")
		f.Saved = true
		if in.Target != "" {
			target := h.wishByID(in.Target)
			if target == nil || !sameGame(target.edition, f.edition) {
				return invalid
			}
			if f.Wish != in.Target {
				f.Audience = "private"
			}
			f.Wish = in.Target
		}
		in.ID = f.ID
	} else {
		if i < 0 {
			return errNotFound
		}
		f := &h.Offers[i]
		switch in.Action {
		case "save":
			f.Saved = true
		case "review":
			f.observe(offerInput{edition: f.edition, quote: quote{Price: f.Price, Shipping: f.Shipping, Fees: f.Fees, Currency: f.Currency, State: in.State}, URL: f.URL, Listing: f.Listing, Uncertain: f.Uncertain}, "")
			if f.quote.validate() != nil {
				return invalid
			}
		case "connect":
			target := h.wishByID(in.Target)
			if !validAudience(in.Audience) || in.Target != "" && (target == nil || !sameGame(target.edition, f.edition)) {
				return invalid
			}
			if in.Audience != "private" && (!matchesWish(target, f) || !includes(target.Audience, in.Audience) || f.State != "seen") {
				return invalid
			}
			f.Wish = in.Target
			f.Saved = true
			f.Audience = in.Audience
		case "toWish":
			v := wish{edition: f.edition, ID: randID(), Audience: "private", AllowUsed: f.Condition != "new"}
			v.Condition = ""
			if v.validate() != nil {
				return invalid
			}
			for _, a := range h.Wishes {
				if !a.Complete && compatible(a.edition, v.edition) && compatible(v.edition, a.edition) {
					v = a
					break
				}
			}
			if h.wishByID(v.ID) == nil {
				h.Wishes = append(h.Wishes, v)
			}
			f.Wish = v.ID
			f.Saved = true
			f.Audience = "private"
		default:
			return invalid
		}
	}
	if among(in.Action, "review", "discard", "accept", "offer") {
		_, err := tx.Exec("DELETE FROM gift_reports WHERE owner=? AND offer=?", owner, in.ID)
		return err
	}
	return nil
}
