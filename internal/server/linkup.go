package server

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"

	qrcode "github.com/skip2/go-qrcode"
)

// Only the first-party public page, never a guest link, listing or arbitrary
// target. Use the immutable ID even if a vanity alias was chosen.
func (s *Server) publicTarget(r *http.Request, owner, item string) (string, error) {
	var raw []byte
	e := s.db.QueryRowContext(r.Context(), `SELECT config FROM showcases WHERE id=? AND audience='public' AND (expires=0 OR expires>?) AND (?='' OR owner=?)`, r.PathValue("id"), now(), owner, owner).Scan(&raw)
	if e != nil {
		return "", e
	}
	var b boardInfo
	if e = json.Unmarshal(raw, &b); e != nil {
		return "", e
	}
	q := url.Values{"show": {b.ID}}
	if item != "" {
		if !slices.Contains(b.Items, item) {
			return "", errNotFound
		}
		q.Set("item", item)
	}
	return s.cfg.Origin + "/?" + q.Encode(), nil
}
func (s *Server) showcaseQR(w http.ResponseWriter, r *http.Request) {
	_, owner, e := s.activeBoard(r.Context(), r.PathValue("id"))
	if e != nil {
		bad(w, e)
		return
	}
	if !s.allowed("qr:"+owner, 120) {
		bad(w, errLimit)
		return
	}
	dest, e := s.publicTarget(r, owner, r.URL.Query().Get("item"))
	if e != nil {
		bad(w, e)
		return
	}
	png, e := qrcode.Encode(dest, qrcode.Medium, 512)
	if e != nil {
		bad(w, errTemporary)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Content-Disposition", `inline; filename="OneLeft.png"`)
	_, _ = w.Write(png)
}

const linkUpOrigin = "https://link.kaicorplabs.com"

var keyForm = regexp.MustCompile(`^lk_live_[a-f0-9]{48}$`)
var slugForm = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,96}$`)

func (s *Server) shorten(w http.ResponseWriter, r *http.Request, u user) error {
	var in struct {
		Key  string `json:"key"`
		Item string `json:"item"`
	}
	if parse(r, &in) != nil || !keyForm.MatchString(in.Key) {
		return invalid
	}
	dest, e := s.publicTarget(r, u.owner, in.Item)
	if e != nil {
		return e
	}
	if !s.allowed("linkup:"+u.owner, 10) {
		return errLimit
	}
	short, e := s.shortLink(r.Context(), dest, in.Key)
	if e != nil {
		return e
	}
	respond(w, 201, m{"url": short})
	return nil
}
func (s *Server) shortLink(ctx context.Context, dest, key string) (string, error) {
	// A development instance must never send a credential or a localhost URL
	// to production. Tests inject a local transport.
	if s.client == nil || s.local() && s.client.Transport == nil {
		return "", errTemporary
	}
	client := *s.client
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	client.Jar = nil
	b := encoded(m{"url": dest, "title": "OneLeft", "redirect_type": 302})
	req, e := http.NewRequestWithContext(ctx, "POST", linkUpOrigin+"/api/links", bytes.NewReader(b))
	if e != nil {
		return "", errTemporary
	}
	req.Header.Set("Authorization", "Bearer "+key)
	req.Header.Set("Content-Type", "application/json")
	res, e := client.Do(req)
	if e != nil {
		return "", errTemporary
	}
	defer res.Body.Close()
	if res.StatusCode == 401 || res.StatusCode == 403 {
		return "", errForbidden
	}
	if res.StatusCode == 429 {
		return "", errLimit
	}
	if res.StatusCode != 201 {
		return "", errTemporary
	}
	var v struct {
		Short string `json:"short_url"`
		Link  struct {
			Slug   string `json:"slug"`
			Target string `json:"target_url"`
		} `json:"link"`
	}
	if json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&v) != nil || !slugForm.MatchString(v.Link.Slug) ||
		v.Short != linkUpOrigin+"/"+v.Link.Slug || v.Link.Target != dest {
		return "", errTemporary
	}
	return v.Short, nil
}
