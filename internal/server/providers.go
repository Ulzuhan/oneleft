package server

import (
	"context"
	"encoding/json"
	"github.com/Ulzuhan/oneleft/internal/library"
	"github.com/Ulzuhan/oneleft/internal/steam"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var steamID = regexp.MustCompile("^[0-9]{17}$")
var igdbImage = regexp.MustCompile("^[a-zA-Z0-9_-]{2,72}$")

// Provider URLs are fixed. The client never follows a redirect with credentials,
// and a provider error must not surface a request URL, token or response body.
func (s *Server) providerData(req *http.Request, limit int64) ([]byte, error) {
	resp, e := s.client.Do(req)
	if e != nil {
		return nil, errTemporary
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, errTemporary
	}
	raw, e := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if e != nil || int64(len(raw)) > limit {
		return nil, errTemporary
	}
	return raw, nil
}

func (s *Server) ownedGames(ctx context.Context, id string) ([]steam.Item, error) {
	req, e := http.NewRequestWithContext(ctx, "GET", "https://api.steampowered.com/IPlayerService/GetOwnedGames/v1/?include_appinfo=true&format=json&steamid="+id, nil)
	if e != nil {
		return nil, invalid
	}
	req.Header.Set("X-WebAPI-Key", s.cfg.SteamKey)
	data, e := s.providerData(req, 12<<20)
	if e != nil {
		return nil, e
	}
	var body struct {
		Response struct {
			Count *int         `json:"game_count"`
			Games []steam.Item `json:"games"`
		} `json:"response"`
	}
	if json.Unmarshal(data, &body) != nil {
		return nil, errTemporary
	}
	reply := body.Response
	if reply.Count == nil || *reply.Count == 0 && len(reply.Games) == 0 {
		return nil, errNotFound
	}
	if len(reply.Games) != *reply.Count || len(reply.Games) > 20000 {
		return nil, invalid
	}
	for _, g := range reply.Games {
		if !library.Title(g.Name, 240) {
			return nil, invalid
		}
	}
	return reply.Games, nil
}

func (s *Server) igdbEnabled() bool { return s.cfg.IGDBClient != "" && s.cfg.IGDBSecret != "" }
func (s *Server) igdbAuth(ctx context.Context) (string, error) {
	s.providerLock.Lock()
	defer s.providerLock.Unlock()
	if time.Now().Before(s.igdbNext) {
		return "", errLimit
	}
	s.igdbNext = time.Now().Add(260 * time.Millisecond)
	if s.igdbUntil > now()+90 {
		return s.igdbToken, nil
	}
	form := url.Values{"client_id": {s.cfg.IGDBClient}, "client_secret": {s.cfg.IGDBSecret}, "grant_type": {"client_credentials"}}
	req, e := http.NewRequestWithContext(ctx, "POST", "https://id.twitch.tv/oauth2/token", strings.NewReader(form.Encode()))
	if e != nil {
		return "", invalid
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	data, e := s.providerData(req, 8192)
	if e != nil {
		return "", e
	}
	var grant struct {
		Token   string `json:"access_token"`
		Expires int64  `json:"expires_in"`
	}
	if json.Unmarshal(data, &grant) != nil || grant.Token == "" || grant.Expires <= 0 {
		return "", errTemporary
	}
	s.igdbToken = grant.Token
	s.igdbUntil = now() + grant.Expires
	return grant.Token, nil
}

func (s *Server) coverSearch(w http.ResponseWriter, r *http.Request, u user) error {
	if !s.igdbEnabled() {
		return errNotFound
	}
	var in struct {
		Title string `json:"title"`
	}
	if parse(r, &in) != nil || !library.Title(in.Title, 240) {
		return invalid
	}
	if !s.allowed("covers:"+u.owner, 12) {
		return errLimit
	}
	// Send only the explicitly submitted search terms.
	term := library.Normalize(in.Title)
	if len(term) < 2 {
		return invalid
	}
	token, e := s.igdbAuth(r.Context())
	if e != nil {
		return e
	}
	q := "fields name,platforms.name,cover.image_id,first_release_date; search " + strconv.Quote(term) + "; where cover != null; limit 6;"
	req, e := http.NewRequestWithContext(r.Context(), "POST", "https://api.igdb.com/v4/games", strings.NewReader(q))
	if e != nil {
		return invalid
	}
	req.Header.Set("Client-ID", s.cfg.IGDBClient)
	req.Header.Set("Authorization", "Bearer "+token)
	raw, e := s.providerData(req, 128<<10)
	if e != nil {
		return e
	}
	var entries []struct {
		Name      string
		Platforms []struct{ Name string }
		Cover     struct {
			Image string `json:"image_id"`
		}
		Release int64 `json:"first_release_date"`
	}
	if json.Unmarshal(raw, &entries) != nil {
		return errTemporary
	}
	out := []m{}
	for _, x := range entries {
		if !library.Title(x.Name, 240) || !igdbImage.MatchString(x.Cover.Image) {
			continue
		}
		sys := []string{}
		for _, p := range x.Platforms {
			if library.Title(p.Name, 80) {
				sys = append(sys, p.Name)
			}
		}
		year := 0
		if x.Release > 0 {
			year = time.Unix(x.Release, 0).UTC().Year()
		}
		out = append(out, m{"title": x.Name, "systems": sys, "image": x.Cover.Image, "year": year})
	}
	respond(w, 200, m{"results": out})
	return nil
}

func (s *Server) coverFile(w http.ResponseWriter, r *http.Request, u user) error {
	id := r.PathValue("id")
	if !s.igdbEnabled() || !igdbImage.MatchString(id) {
		return errNotFound
	}
	if !s.allowed("coverFiles:"+u.owner, 100) {
		return errLimit
	}
	req, e := http.NewRequestWithContext(r.Context(), "GET", "https://images.igdb.com/igdb/image/upload/t_cover_big/"+id+".jpg", nil)
	if e != nil {
		return invalid
	}
	b, e := s.providerData(req, 2<<20)
	if e != nil {
		return e
	}
	if http.DetectContentType(b) != "image/jpeg" {
		return errTemporary
	}
	w.Header().Set("Content-Type", "image/jpeg")
	_, e = w.Write(b)
	return e
}
