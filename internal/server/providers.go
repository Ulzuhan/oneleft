package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/Ulzuhan/oneleft/internal/library"
	"github.com/Ulzuhan/oneleft/internal/platform"
	"github.com/Ulzuhan/oneleft/internal/steam"
	"image/jpeg"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

var errIGDBAuth = errors.New("IGDB credentials expired")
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
	if req.URL.Host == "api.igdb.com" && resp.StatusCode == http.StatusUnauthorized {
		return nil, errIGDBAuth
	}
	if req.URL.Host == "api.igdb.com" && resp.StatusCode == http.StatusTooManyRequests {
		return nil, errLimit
	}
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

func providerClient() *http.Client {
	return &http.Client{Timeout: 9 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

// CheckIGDB is an explicit, operator-only diagnostic. It never opens the
// collection, creates a session, or accepts a player-supplied title or URL.
func CheckIGDB(ctx context.Context, clientID, secret string) error {
	s := &Server{cfg: Config{IGDBClient: clientID, IGDBSecret: secret}, client: providerClient(), igdbSlots: make(chan struct{}, 1), limited: make(map[string]window)}
	defer s.client.CloseIdleConnections()
	return s.checkIGDB(ctx)
}

func (s *Server) checkIGDB(ctx context.Context) error {
	if !s.igdbEnabled() {
		return errors.New("IGDB is not configured")
	}
	const title = "Super Mario Odyssey"
	results, err := s.findCovers(ctx, "diagnostic", title, coverFilter{System: "sw", Year: 2017, Strict: true})
	if err != nil {
		return errors.New("IGDB search failed")
	}
	if len(results) == 0 {
		return errors.New("IGDB reference edition not found")
	}
	image, err := s.igdbJPEG(ctx, "diagnostic", results[0].Image)
	if err != nil {
		return errors.New("IGDB image unavailable")
	}
	info, err := jpeg.DecodeConfig(bytes.NewReader(image))
	if err != nil || info.Width < 1 || info.Height < 1 {
		return errors.New("invalid IGDB cover")
	}
	return nil
}

func (s *Server) igdbEnabled() bool { return s.cfg.IGDBClient != "" && s.cfg.IGDBSecret != "" }
func (s *Server) igdbAuth(ctx context.Context) (string, error) {
	s.providerLock.Lock()
	defer s.providerLock.Unlock()
	// Pace search requests, including fallbacks and retries, across all users.
	if wait := time.Until(s.igdbNext); wait > 0 {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(wait):
		}
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	defer func() { s.igdbNext = time.Now().Add(260 * time.Millisecond) }()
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

type coverFilter struct {
	Query    string `json:"query,omitempty" jsonschema:"Optional alternate public game title to send instead of the saved title. For a double pack try its collection title or a constituent game. Do not include personal data. Mutually exclusive with igdbSlug and fromCandidate."`
	IGDBSlug string `json:"igdbSlug,omitempty" jsonschema:"Exact public IGDB game slug without a URL, for example monster-hunter-stories-collection. Use instead of query or fromCandidate."`
	System   string `json:"system,omitempty" jsonschema:"Platform code, sw for Switch or sw2 for Switch 2"`
	Year     int    `json:"year,omitempty"`
	Edition  string `json:"edition,omitempty" jsonschema:"Optional edition expected on the image"`
	Region   string `json:"region,omitempty" jsonschema:"Optional release region e.g. EU, US, JP. Not proof of the cover's language."`
	Strict   bool   `json:"strict,omitempty" jsonschema:"Only results without a mismatch or missing evidence"`
}
type coverResult struct {
	Title     string   `json:"title"`
	Image     string   `json:"image,omitempty"`
	Year      int      `json:"year"`
	Systems   []string `json:"systems"`
	Regions   []string `json:"regions,omitempty"`
	Flags     []string `json:"flags"`
	Source    string   `json:"source"`
	Candidate string   `json:"candidate,omitempty"`
	score     int
	release   *igdbGame // Only for rechecking a temporary candidate, never sent to the assistant.
}
type igdbGame struct {
	Slug      string
	ID        int
	Name      string
	Platforms []struct {
		ID   int
		Name string
	}
	Cover struct {
		Image string `json:"image_id"`
	}
	Release int64 `json:"first_release_date"`
	Dates   []struct {
		Platform int
		Region   int `json:"release_region"`
		Date     int64
	} `json:"release_dates"`
	Type    int `json:"game_type"`
	Version int `json:"version_parent"`
}

func regionCode(raw string) string {
	switch library.Normalize(raw) {
	case "pal", "eu", "eur", "europe", "europa", "es", "spain", "fr", "de", "uk", "esp", "ita":
		return "EU"
	case "na", "usa", "us", "north america", "ntsc u":
		return "US"
	case "asia", "as":
		return "AS"
	case "jp", "jpn", "japan", "ntsc j":
		return "JP"
	case "au", "aus", "australia":
		return "AU"
	case "kr", "korea":
		return "KR"
	case "cn", "china":
		return "CN"
	case "br", "brazil":
		return "BR"
	case "nz", "new zealand":
		return "NZ"
	case "world", "worldwide", "global":
		return "WW"
	}
	return ""
}
func (g igdbGame) result(term string, f coverFilter) coverResult {
	v := coverResult{Title: g.Name, Image: g.Cover.Image, Source: "IGDB", Flags: []string{}, Systems: []string{}}
	if coverSlug.MatchString(g.Slug) {
		v.Source = "https://www.igdb.com/games/" + g.Slug
	}
	ids := platform.IGDB(f.System)
	ok := f.System == ""
	for _, p := range g.Platforms {
		if library.Title(p.Name, 80) {
			v.Systems = append(v.Systems, p.Name)
		}
		if slices.Contains(ids, p.ID) {
			ok = true
		}
	}
	if !ok {
		v.Flags = append(v.Flags, "platform")
		v.score += 30
	}
	regions := []string{"", "EU", "US", "AU", "NZ", "JP", "CN", "AS", "WW", "KR", "BR"}
	var first int64
	for _, d := range g.Dates {
		if f.System != "" && !slices.Contains(ids, d.Platform) {
			continue
		}
		if d.Region > 0 && d.Region < len(regions) && !slices.Contains(v.Regions, regions[d.Region]) {
			v.Regions = append(v.Regions, regions[d.Region])
		}
		if d.Date > 0 && (first == 0 || first > d.Date) {
			first = d.Date
		}
	}
	if first == 0 {
		first = g.Release
	}
	if first > 0 {
		v.Year = time.Unix(first, 0).UTC().Year()
	}
	title := library.Normalize(g.Name)
	if title != term {
		v.Flags = append(v.Flags, "title")
		v.score += 8
	}
	if f.Year != 0 && f.Year != v.Year {
		v.Flags = append(v.Flags, "year")
		v.score += 3
	}
	if f.Region != "" && !slices.Contains(v.Regions, regionCode(f.Region)) {
		v.Flags = append(v.Flags, "region")
		v.score++
	}
	if f.Edition != "" && !strings.Contains(title, library.Normalize(f.Edition)) || f.Edition == "" && g.Version != 0 {
		v.Flags = append(v.Flags, "edition")
		v.score += 4
	}
	switch g.Type {
	case 1, 2, 3, 5, 6, 7, 12, 13, 14:
		v.Flags = append(v.Flags, "extra")
		v.score += 18
	}
	return v
}

// Resolve the public search separately from the library title. The latter
// stays local when looking up an alias or a specific IGDB entry.
var coverSlug = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,239}$`)

func (f coverFilter) valid() bool {
	return library.Bounded(f.Region, 40) && library.Bounded(f.Edition, 100) &&
		(f.Year == 0 || f.Year >= 1950 && f.Year <= 2100) &&
		(f.System == "" || platform.Known(f.System))
}

func (s *Server) findCovers(ctx context.Context, owner, title string, f coverFilter) ([]coverResult, error) {
	if !s.igdbEnabled() {
		return nil, errNotFound
	}
	if !library.Title(title, 240) || !f.valid() || (f.Query != "" && f.IGDBSlug != "") {
		return nil, invalid
	}
	lookup := title
	if f.Query != "" {
		if !library.Title(f.Query, 240) || strings.Contains(f.Query, "://") || strings.ContainsAny(f.Query, "@\\") || strings.HasPrefix(strings.ToLower(strings.TrimSpace(f.Query)), "www.") {
			return nil, invalid
		}
		lookup = strings.TrimSpace(f.Query)
	}
	term := library.Normalize(lookup)
	if f.IGDBSlug != "" && !coverSlug.MatchString(f.IGDBSlug) || f.IGDBSlug == "" && len(term) < 2 {
		return nil, invalid
	}
	if !s.allowed("covers:"+owner, 12) {
		return nil, errLimit
	}
	// Neither the platform nor the copy's edition, year or region are sent.
	var entries []igdbGame
	var e error
	if f.IGDBSlug != "" {
		entries, e = s.igdbGames(ctx, `where slug = `+strconv.Quote(f.IGDBSlug)+` & cover != null; limit 1;`)
		entries = slices.DeleteFunc(entries, func(g igdbGame) bool { return g.Slug != f.IGDBSlug })
	} else {
		entries, e = s.coverTitles(ctx, lookup, term, f)
	}
	if e != nil {
		return nil, e
	}
	return rankCovers(entries, library.Normalize(title), f), nil
}

func (s *Server) coverTitles(ctx context.Context, title, term string, f coverFilter) ([]igdbGame, error) {
	entries, e := s.igdbGames(ctx, `search `+strconv.Quote(term)+`; where cover != null; limit 18;`)
	if e != nil {
		return nil, e
	}
	exact := slices.ContainsFunc(entries, func(g igdbGame) bool {
		if library.Normalize(g.Name) != term || !igdbImage.MatchString(g.Cover.Image) {
			return false
		}
		// A same-name release on another console can hide a later port.
		v := g.result(term, f)
		return !slices.Contains(v.Flags, "platform") && !slices.Contains(v.Flags, "year")
	})
	if !exact {
		// IGDB search omits some expanded games (e.g. Pokkén Tournament DX).
		// Its name comparison is case insensitive but accent sensitive.
		if filter := exactCoverQuery(title, term); filter != "" {
			more, err := s.igdbGames(ctx, filter)
			if err != nil && len(entries) == 0 {
				return nil, err
			}
			for _, g := range more {
				if library.Normalize(g.Name) == term {
					entries = append(entries, g)
				}
			}
		}
	}
	return entries, nil
}

// Strict matching and warning flags always concern the destination record,
// including when the search used a different title.
func rankCovers(entries []igdbGame, term string, f coverFilter) []coverResult {
	results := []coverResult{}
	for _, g := range entries {
		if !library.Title(g.Name, 240) || !igdbImage.MatchString(g.Cover.Image) {
			continue
		}
		v := g.result(term, f)
		v.release = &g
		// Prioritize a deliberately requested alias within the right system,
		// without making a title mismatch look like an exact match.
		if f.Query != "" && library.Normalize(g.Name) == library.Normalize(f.Query) {
			v.score -= 12
		}
		if !f.Strict || len(v.Flags) == 0 {
			results = append(results, v)
		}
	}
	slices.SortStableFunc(results, func(a, b coverResult) int { return a.score - b.score })
	seen := map[string]bool{}
	unique := []coverResult{}
	for _, v := range results {
		if seen[v.Image] {
			continue
		}
		seen[v.Image] = true
		unique = append(unique, v)
		if len(unique) == 6 {
			break
		}
	}
	return unique
}
func (s *Server) coverSearch(w http.ResponseWriter, r *http.Request, u user) error {
	var in struct {
		coverFilter
		Title string `json:"title"`
	}
	if parse(r, &in) != nil {
		return invalid
	}
	results, e := s.findCovers(r.Context(), u.owner, in.Title, in.coverFilter)
	if e != nil {
		return e
	}
	respond(w, 200, m{"results": results})
	return nil
}
func (s *Server) igdbJPEG(ctx context.Context, owner, id string) ([]byte, error) {
	if !s.igdbEnabled() || !igdbImage.MatchString(id) {
		return nil, errNotFound
	}
	if !s.allowed("coverFiles:"+owner, 100) {
		return nil, errLimit
	}
	req, e := http.NewRequestWithContext(ctx, "GET", "https://images.igdb.com/igdb/image/upload/t_cover_big/"+id+".jpg", nil)
	if e != nil {
		return nil, invalid
	}
	b, e := s.providerData(req, 2<<20)
	if e != nil {
		return nil, e
	}
	if http.DetectContentType(b) != "image/jpeg" {
		return nil, errTemporary
	}
	return b, nil
}
func (s *Server) coverFile(w http.ResponseWriter, r *http.Request, u user) error {
	b, e := s.igdbJPEG(r.Context(), u.owner, r.PathValue("id"))
	if e != nil {
		return e
	}
	w.Header().Set("Content-Type", "image/jpeg")
	_, e = w.Write(b)
	return e
}

const igdbCoverFields = "fields name,slug,platforms.name,cover.image_id,game_type,version_parent,first_release_date,release_dates.release_region,release_dates.platform,release_dates.date; "

var safeTitle = regexp.MustCompile(`^[\p{L}\p{N}\p{M} '’!?.,:&+()/–-]+$`)

func exactCoverQuery(raw, term string) string {
	title := term
	if safeTitle.MatchString(raw) {
		title = strings.TrimSpace(raw)
	}
	// Compare the original title and a sufficiently distinctive suffix, also
	// matching catalogues where the player typed the name without accents.
	expr := "name ~ " + strconv.Quote(title)
	words := strings.Fields(term)
	if len(words) >= 3 {
		suffix := strings.Join(words[1:], " ")
		if len([]rune(suffix)) >= 9 && safeTitle.MatchString(suffix) {
			expr += " | name ~ *" + strconv.Quote(suffix) + "*"
		}
	}
	if !safeTitle.MatchString(title) {
		return ""
	}
	return "where (" + expr + ") & cover != null; limit 24;"
}

func (s *Server) igdbGames(ctx context.Context, query string) ([]igdbGame, error) {
	select {
	case s.igdbSlots <- struct{}{}:
		defer func() { <-s.igdbSlots }()
	default:
		return nil, errLimit
	}
	for attempt := 0; attempt < 2; attempt++ {
		token, e := s.igdbAuth(ctx)
		if e != nil {
			return nil, e
		}
		req, e := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.igdb.com/v4/games", strings.NewReader(igdbCoverFields+query))
		if e != nil {
			return nil, invalid
		}
		req.Header.Set("Client-ID", s.cfg.IGDBClient)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "text/plain")
		req.Header.Set("Accept", "application/json")
		raw, e := s.providerData(req, 512<<10)
		if e == errIGDBAuth {
			// A token can be revoked early. Invalidate only this generation.
			s.providerLock.Lock()
			if s.igdbToken == token {
				s.igdbToken = ""
				s.igdbUntil = 0
			}
			s.providerLock.Unlock()
			continue
		}
		if e != nil {
			return nil, e
		}
		var entries []igdbGame
		if json.Unmarshal(raw, &entries) != nil || entries == nil {
			return nil, errTemporary
		}
		return entries, nil
	}
	return nil, errTemporary
}
