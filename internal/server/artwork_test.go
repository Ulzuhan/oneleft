package server

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func artLab(t *testing.T, size int) *lab {
	l := setup(t)
	l.s.cfg.IGDBClient = "test"
	l.s.cfg.IGDBSecret = "test"
	l.s.client = &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
		var body string
		switch r.URL.Host {
		case "id.twitch.tv":
			body = `{"access_token":"test","expires_in":3600}`
		case "api.igdb.com":
			data, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(data), `search "super mario odyssey"`) || strings.Contains(string(data), "secret shop") {
				t.Fatal("not a public title")
			}
			body = `[{"name":"Super Mario Odyssey","first_release_date":1509062400,"platforms":[{"id":130,"name":"Nintendo Switch"}],"cover":{"image_id":"coTest"}}]`
		case "images.igdb.com":
			if r.URL.Path != "/igdb/image/upload/t_cover_big/coTest.jpg" || r.Header.Get("Authorization") != "" {
				t.Fatal("unexpected download")
			}
			body = string(testJPG(t, size))
		default:
			t.Fatal("unexpected host")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	return l
}
func artGame(t *testing.T, l *lab, value string) {
	t.Helper()
	rec := shelf(t, l, "a")
	g := rec.Games[0]
	g.Cover = value
	l.send(t, "a", "POST", "/api/v1/changes", m{"version": rec.Version, "games": []any{g}}, 200)
}
func artPage(t *testing.T, l *lab, listed bool) string {
	p := boardPlan(t, l, "public")
	p["plan"].(m)["alias"] = "qa-player"
	p["plan"].(m)["unlisted"] = !listed
	return publish(t, l, p)
}
func pageArt(t *testing.T, l *lab, id string) string {
	t.Helper()
	v := l.send(t, "", "GET", boardsAPI+"/"+id, nil, 200)["view"].(m)
	if strings.Contains(string(encoded(v)), "/api/v1/photos/") || strings.Contains(string(encoded(v)), "coTest") {
		t.Fatal("provider or photo id visible")
	}
	token, _ := v["owned"].([]any)[0].(m)["poster"].(string)
	return token
}

func TestPublicArtwork(t *testing.T) {
	l := artLab(t, 22)
	artGame(t, l, igdbPath+"coTest")
	personal := shelf(t, l, "a").Games[0].Cover
	l.send(t, "", "GET", personal, nil, 401)
	l.send(t, "b", "GET", personal, nil, 404)
	id := artPage(t, l, true)
	token := pageArt(t, l, id)
	_, key := l.key(t, "a", true)
	info := l.tool(t, key, "profiles", m{})["profiles"].([]any)[0].(m)
	if info["titles"] != float64(1) || info["artworkTitles"] != float64(1) || info["copies"] != float64(1) {
		t.Fatal("bad profile counts")
	}
	if l.tool(t, key, "cover_status", m{"includeExisting": true})["entries"].([]any)[0].(m)["verifiedIGDB"] != true {
		t.Fatal("missing provenance")
	}
	l.send(t, "", "GET", boardsAPI, nil, 401)
	if l.send(t, "b", "GET", boardsAPI, nil, 200)["raw"] != "[]" {
		t.Fatal("cross-owner page")
	}
	own := l.send(t, "a", "GET", boardsAPI, nil, 200)["raw"].(string)
	if !strings.Contains(own, `"artworkTitles":1`) || strings.Contains(own, "poster") {
		t.Fatal("unexpected owner page")
	}
	if !giftID.MatchString(token) || strings.Contains(personal, token) {
		t.Fatal("missing anonymous token")
	}
	path := "/api/v1/artwork/" + token
	l.send(t, "", "GET", "/api/v1/artwork/"+strings.TrimPrefix(personal, "/api/v1/photos/"), nil, 404)
	_, expected, _ := toJPEG(dataJPEG(t, 22))
	l.s.client = &http.Client{Transport: fakeTransport(func(*http.Request) (*http.Response, error) { t.Fatal("visitor contacted provider"); return nil, nil })}
	if bytes.Compare([]byte(l.send(t, "", "GET", path, nil, 200)["raw"].(string)), expected) != 0 {
		t.Fatal("wrong JPEG")
	}
	if pageArt(t, l, publish(t, l, boardPlan(t, l, "family"))) != "" {
		t.Fatal("family changed")
	}
	if _, e := l.s.db.Exec("UPDATE showcases SET expires=? WHERE id=?", now()-1, id); e != nil {
		t.Fatal(e)
	}
	l.send(t, "", "GET", path, nil, 404)
	l.send(t, "b", "GET", path, nil, 404)
	l.send(t, "a", "GET", path, nil, 200)
	share := l.send(t, "a", "POST", "/api/v1/shares", m{"version": shelf(t, l, "a").Version, "scope": "profile", "audience": "public"}, 201)
	url := "/api/v1/shares/" + share["id"].(string)
	if !strings.Contains(string(encoded(l.send(t, "", "GET", url, nil, 200))), posterField(token)) {
		t.Fatal("legacy profile")
	}
	l.send(t, "", "GET", path, nil, 200)
	l.send(t, "a", "DELETE", url, nil, 204)
	l.send(t, "", "GET", path, nil, 404)
	l.send(t, "a", "GET", personal, nil, 200)
}
func TestLegacyArtExactOnly(t *testing.T) {
	for _, size := range []int{22, 30} {
		l := artLab(t, size)
		artGame(t, l, dataJPEG(t, 22))
		rec := shelf(t, l, "a")
		id := artPage(t, l, true)
		if pageArt(t, l, id) != "" {
			t.Fatal("direct upload published")
		}
		if _, e := l.s.db.Exec("UPDATE showcases SET config=json_remove(CAST(config AS TEXT),'$.titles') WHERE id=?", id); e != nil {
			t.Fatal(e)
		}
		directory := l.send(t, "", "GET", "/api/v1/directory", nil, 200)
		if !strings.Contains(directory["raw"].(string), `"n":1`) {
			t.Fatal("legacy count")
		}
		before := l.send(t, "", "GET", boardsAPI+"/"+id, nil, 200)
		d, e := l.s.VerifyPublicArt(t.Context(), "@qa-player", false)
		if e != nil || d.Eligible != 1 || d.Updated != 0 || pageArt(t, l, id) != "" {
			t.Fatal("unexpected dry run", d, e)
		}
		r, e := l.s.VerifyPublicArt(t.Context(), "@qa-player", true)
		if e != nil || r.Eligible != 1 {
			t.Fatal(r, e)
		}
		after := l.send(t, "", "GET", boardsAPI+"/"+id, nil, 200)
		if size == 22 {
			if r.Updated != 1 || r.Matched != 1 || pageArt(t, l, id) == "" || before["revision"] == after["revision"] {
				t.Fatal(r)
			}
			delete(after["view"].(m)["owned"].([]any)[0].(m), "poster")
			after["revision"] = before["revision"]
			again, e := l.s.VerifyPublicArt(t.Context(), "@qa-player", true)
			if e != nil || again.Updated != 0 || again.Eligible != 0 {
				t.Fatal("repeat", e, again)
			}
		} else if r.Updated != 0 || r.Unmatched != 1 || pageArt(t, l, id) != "" {
			t.Fatal(r)
		}
		if !bytes.Equal(encoded(before), encoded(after)) || !bytes.Equal(encoded(rec), encoded(shelf(t, l, "a"))) {
			t.Fatal("republished private state")
		}
	}
	l := artLab(t, 22)
	artGame(t, l, dataJPEG(t, 22))
	artPage(t, l, false)
	if _, e := l.s.VerifyPublicArt(t.Context(), "@qa-player", true); e == nil {
		t.Fatal("unlisted")
	}
}
func TestDirectoryCountsTitles(t *testing.T) {
	l := artLab(t, 22)
	rec := shelf(t, l, "a")
	g := rec.Games[0]
	dup := g.Copies[0]
	dup.ID = "second"
	dup.Kind = "digital"
	g.Copies = append(g.Copies, dup)
	l.send(t, "a", "POST", "/api/v1/changes", m{"games": []any{g}, "version": rec.Version}, 200)
	id := artPage(t, l, true)
	if len(l.send(t, "", "GET", boardsAPI+"/"+id, nil, 200)["view"].(m)["owned"].([]any)) != 2 {
		t.Fatal("lost a copy")
	}
	var rows []m
	if json.Unmarshal([]byte(l.send(t, "", "GET", "/api/v1/directory", nil, 200)["raw"].(string)), &rows) != nil || len(rows) != 1 || rows[0]["n"] != float64(1) || rows[0]["alias"] != "qa-player" {
		t.Fatal("directory", rows)
	}
}
