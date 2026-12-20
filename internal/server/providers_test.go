package server

import (
	"bytes"
	"github.com/Ulzuhan/oneleft/internal/library"
	"io"
	"net/http"
	"strings"
	"testing"
)

type fakeTransport func(*http.Request) (*http.Response, error)

func (f fakeTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestExternalProvidersOptIn(t *testing.T) {
	l := setup(t)
	steam := "/api/v1/steam/preview"
	igdb := "/api/v1/covers/search"
	user := m{"version": 1, "steamId": "76561198000000000"}
	l.send(t, "a", "POST", steam, user, 404)
	l.send(t, "a", "POST", igdb, m{"title": "Example"}, 404)
	mode := "private"
	l.s.cfg.SteamKey = "test"
	l.s.cfg.IGDBClient = "id"
	l.s.cfg.IGDBSecret = "private"
	l.s.client = &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
		body := ""
		if r.URL.Scheme != "https" || strings.Contains(r.URL.String(), "private") || r.Header.Get("Cookie") != "" {
			t.Fatal("bad request")
		}
		switch r.URL.Host {
		case "api.steampowered.com":
			if r.Header.Get("x-webapi-key") != "test" || r.URL.Query().Get("steamid") != user["steamId"] {
				t.Fatal("unexpected Steam request")
			}
			body = `{"response":{}}`
			if mode == "partial" {
				body = `{"response":{"game_count":2,"games":[{"name":"One","appid":45}]}}`
			}
			if mode == "full" {
				body = `{"response":{"game_count":1,"games":[{"name":"Test library","appid":42,"playtime_forever":72}]}}`
			}
		case "id.twitch.tv":
			if r.FormValue("client_secret") != "private" {
				t.Fatal("missing configuration")
			}
			body = `{"access_token":"test-igdb","expires_in":3600}`
		case "api.igdb.com":
			data, _ := io.ReadAll(r.Body)
			if !bytes.Contains(data, []byte(`search "example"`)) || r.Header.Get("Authorization") != "Bearer test-igdb" || bytes.ContainsAny(data, "@") {
				t.Fatal("metadata leak")
			}
			body = `[{"name":"Example","cover":{"image_id":"one12"},"platforms":[{"name":"PC"}]},{"name":"bad","cover":{"image_id":"//host"}}]`
		case "images.igdb.com":
			if r.Header.Get("Authorization") != "" || r.URL.Path != "/igdb/image/upload/t_cover_big/one12.jpg" {
				t.Fatal("wrong image request")
			}
			body = "not image"
		default:
			t.Fatal("unexpected provider")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	l.send(t, "a", "POST", steam, user, 404)
	mode = "partial"
	l.send(t, "a", "POST", steam, user, 400)
	mode = "full"
	l.send(t, "a", "POST", steam, user, 200)
	if rec := shelf(t, l, "a"); rec.Version != 1 {
		t.Fatal("preview altered shelf")
	}
	q := l.send(t, "a", "POST", igdb, m{"title": "Example"}, 200)
	if len(q["results"].([]any)) != 1 {
		t.Fatal("cover results")
	}
	l.send(t, "a", "GET", "/api/v1/covers/igdb/one12", nil, 503)
}
func TestMergeAndUndo(t *testing.T) {
	l := setup(t)
	one := library.Game{ID: 100000, Name: "Title A", State: "playing", Hrs: 12, Platforms: []string{"sw"}, Genre: "rpg", Note: "A", Copies: []library.Copy{{ID: "one", Kind: "physical", Sys: "sw"}}}
	two := one
	two.Name = "Title B"
	two.ID++
	two.Note = "B"
	two.Hrs = 5
	two.Copies = []library.Copy{{ID: "two", Kind: "physical", Sys: "sw"}}
	l.send(t, "a", "POST", "/api/v1/changes", m{"version": 1, "games": []library.Game{one, two}, "pins": []int{one.ID, 10001}, "lists": []library.List{{ID: "a", Label: "test", Games: []int{one.ID, two.ID}}}}, 200)
	p := "/api/v1/games/merge"
	body := m{"version": 2, "from": one.ID, "to": two.ID, "preview": true}
	result := l.send(t, "a", "POST", p, body, 200)
	if result["duplicate"] != true || result["progress"] != true {
		t.Fatal("missing warning")
	}
	body["preview"] = false
	l.send(t, "a", "POST", p, body, 409)
	body["progress"] = one.ID
	body["confirmSame"] = true
	l.send(t, "a", "POST", p, body, 200)
	rec := shelf(t, l, "a")
	merged := rec.Find(two.ID)
	if rec.Find(one.ID) != nil || merged.Hrs != 12 || merged.Note != "B\n\nA" || len(merged.Copies) != 2 || len(rec.Lists[0].Games) != 1 || rec.Pins[0] != two.ID {
		t.Fatal("bad merge")
	}
	info := l.send(t, "a", "GET", "/api/v1/history", nil, 200)["history"].([]any)[0].(m)
	l.send(t, "a", "POST", "/api/v1/history/"+info["id"].(string)+"/undo", m{"version": 3}, 200)
	rec = shelf(t, l, "a")
	if rec.Find(one.ID).Note != "A" || rec.Find(two.ID).Hrs != 5 || rec.Pins[0] != one.ID || len(rec.Lists[0].Games) != 2 {
		t.Fatal("merge undo")
	}
}
