package server

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Ulzuhan/oneleft/internal/library"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestAlternateCoverSearchAndReview(t *testing.T) {
	l := setup(t)
	server := httptest.NewUnstartedServer(l.s)
	defer server.Close()
	l.s.cfg.Origin = "http://" + server.Listener.Addr().String()
	server.Start()
	const doubleTitle = "Monster Hunter Stories 1+2 Double Pack"
	const alias = "Monster Hunter Stories Collection"
	const slug = "monster-hunter-stories-collection"
	const first = "Monster Hunter Stories"
	pack := library.Game{ID: 100000, Name: doubleTitle, Platforms: []string{"sw"}, Genre: "rpg", Year: 2024, State: "playing", Note: "keep private", Copies: []library.Copy{{ID: "case", Sys: "sw", Kind: "physical", Edition: "my collector edition", Store: "private shop"}}}
	one := library.Game{ID: 100001, Name: first, Platforms: []string{"3ds"}, Year: 2016, Genre: "rpg", State: "playing", Copies: []library.Copy{{ID: "card", Sys: "3ds", Kind: "physical"}}}
	l.send(t, "a", "POST", "/api/v1/changes", m{"version": 1, "games": []library.Game{pack, one}, "pins": []int{pack.ID}}, 200)
	l.s.cfg.IGDBClient, l.s.cfg.IGDBSecret = "test", "test"
	access := func(write bool) string {
		id, k := l.key(t, "a", write)
		l.send(t, "a", "POST", "/api/v1/connections/"+id+"/access", m{"igdb": true}, 200)
		return k
	}
	key, another, reader := access(true), access(true), access(false)
	const bundle = `[{"slug":"monster-hunter-stories-collection","name":"Monster Hunter Stories Collection","game_type":3,"platforms":[{"id":130,"name":"Nintendo Switch"}],"first_release_date":1718323200,"cover":{"image_id":"collectionImage"}}]`
	const original = `[{"slug":"monster-hunter-stories","name":"Monster Hunter Stories","platforms":[{"id":37,"name":"Nintendo 3DS"}],"first_release_date":1475884800,"cover":{"image_id":"first3ds"}},{"slug":"monster-hunter-stories-switch","name":"Monster Hunter Stories","platforms":[{"id":130,"name":"Nintendo Switch"}],"first_release_date":1718323200,"cover":{"image_id":"firstSwitch"}}]`
	l.s.client = &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
		var body string
		switch r.URL.Host {
		case "id.twitch.tv":
			body = `{"access_token":"test","expires_in":3600}`
		case "api.igdb.com":
			raw, _ := io.ReadAll(r.Body)
			statement := strings.TrimPrefix(string(raw), igdbCoverFields)
			switch statement {
			case `search "monster hunter stories collection"; where cover != null; limit 18;`, `where slug = "monster-hunter-stories-collection" & cover != null; limit 1;`:
				body = bundle
			case `search "monster hunter stories"; where cover != null; limit 18;`:
				body = original
			case `where slug = "unknown" & cover != null; limit 1;`:
				body = original
			default:
				t.Errorf("sent unexpected search or private metadata: %s", statement)
				body = "[]"
			}
		case "images.igdb.com":
			if !strings.HasSuffix(r.URL.Path, "/firstSwitch.jpg") {
				t.Error("unexpected artwork")
			}
			body = string(testJPG(t, 21))
		default:
			t.Error("unexpected server")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	ctx := context.Background()
	session, err := mcp.NewClient(&mcp.Implementation{Name: "oneleft-test", Version: "1"}, nil).Connect(ctx, &mcp.StreamableClientTransport{Endpoint: server.URL + "/mcp", HTTPClient: &http.Client{Transport: bearer(key)}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	search := func(q m) m {
		t.Helper()
		result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "cover_search", Arguments: q})
		if err != nil || result.IsError {
			t.Fatalf("MCP cover_search: %v %v", err, result)
		}
		raw := string(encoded(result.StructuredContent))
		if strings.Contains(raw, "collectionImage") || strings.Contains(raw, "firstSwitch") || strings.Contains(raw, "private shop") || strings.Contains(raw, "collector edition") {
			t.Fatal("leaked image or private data")
		}
		return result.StructuredContent.(m)
	}
	firstHit := func(r m) m {
		t.Helper()
		list := r["candidates"].([]any)
		if len(list) == 0 {
			t.Fatal("missing result")
		}
		return list[0].(m)
	}
	for _, q := range []m{{"gameId": pack.ID, "query": alias}, {"gameId": pack.ID, "igdbSlug": slug}} {
		r := search(q)
		h := firstHit(r)
		if r["targetTitle"] != doubleTitle || h["title"] != alias || h["source"] != "https://www.igdb.com/games/"+slug || !slices.Contains(h["flags"].([]any), any("title")) || h["candidate"] == nil {
			t.Fatal(r)
		}
	}
	for _, q := range []m{{"gameId": pack.ID, "query": alias, "strict": true}, {"gameId": pack.ID, "igdbSlug": "unknown"}} {
		if len(search(q)["candidates"].([]any)) != 0 {
			t.Fatal("mismatched entry passed filter")
		}
	}
	input := m{"gameId": pack.ID, "query": first}
	if h := firstHit(l.tool(t, reader, "cover_search", input)); h["candidate"] != nil || h["image"] != nil {
		t.Fatal("read-only token issued a write reference")
	}
	if h := firstHit(search(input)); h["year"] != float64(2024) || slices.Contains(h["flags"].([]any), any("platform")) {
		t.Fatal("wrong system ranked first", h)
	}
	source := search(m{"gameId": one.ID, "query": first})
	hits := source["candidates"].([]any)
	if hits[0].(m)["year"] != float64(2016) {
		t.Fatal("wrong original edition")
	}
	old := hits[1].(m)["candidate"]
	recheck := m{"fromCandidate": old, "gameId": pack.ID}
	l.send(t, another, "POST", toolURL+"cover_search", recheck, 404)
	l.send(t, reader, "POST", toolURL+"cover_search", recheck, 403)
	l.send(t, key, "POST", toolURL+"propose_covers", m{"requestId": randID(), "items": []m{{"gameId": pack.ID, "candidate": old}}}, 404)
	fresh := search(recheck)
	candidate := firstHit(fresh)
	flags := candidate["flags"].([]any)
	if fresh["expires"] != source["expires"] || candidate["candidate"] == old || !slices.Contains(flags, any("reused")) || !slices.Contains(flags, any("title")) || slices.Contains(flags, any("platform")) || slices.Contains(flags, any("year")) {
		t.Fatal("wrong candidate retarget", fresh)
	}
	task, v := l.request(t, key, "propose_covers", m{"items": []m{{"gameId": pack.ID, "candidate": candidate["candidate"]}}})
	preview := v["preview"].(m)["items"].([]any)[0].(m)
	if preview["title"] != doubleTitle || preview["candidate"].(m)["title"] != first || v["blocked"] != true {
		t.Fatal("ambiguous preview", v)
	}
	before := shelf(t, l, "a")
	path := taskURL + task
	l.send(t, "a", "POST", path+"/upload", m{"gameId": pack.ID}, 200)
	pending := shelf(t, l, "a")
	if pending.Find(pack.ID).Cover != "" || before.Version != pending.Version {
		t.Fatal("changed prior to owner approval")
	}
	l.accept(t, key, task, l.send(t, "a", "GET", path, nil, 200))
	after := shelf(t, l, "a")
	result := after.Find(pack.ID)
	if result.Name != doubleTitle || result.Cover == "" || !reflect.DeepEqual(*after.Find(one.ID), *before.Find(one.ID)) || !reflect.DeepEqual(before.Pins, after.Pins) {
		t.Fatal("changed something besides the pack cover")
	}
	saved := *before.Find(pack.ID)
	saved.Cover, saved.Touched = result.Cover, result.Touched
	if !reflect.DeepEqual(saved, *result) {
		t.Fatal("cover updated unrelated metadata")
	}
	if _, e := l.s.db.Exec("UPDATE assistant_images SET expires=1 WHERE id=?", old); e != nil {
		t.Fatal(e)
	}
	l.send(t, key, "POST", toolURL+"cover_search", recheck, 404)
	for _, q := range []m{{"query": alias, "igdbSlug": slug}, {"query": "  "}, {"query": "https://example.org/image"}, {"query": "private@example.org"}, {"query": "a\nb"}, {"query": strings.Repeat("f", 241)}, {"igdbSlug": "../x"}, {"igdbSlug": "https://www.igdb.com/games/title"}, {"fromCandidate": old, "query": alias}, {"fromCandidate": "x"}} {
		q["gameId"] = pack.ID
		l.send(t, key, "POST", toolURL+"cover_search", q, 400)
	}
}
func TestAlternateNameDoesNotHideLaterPort(t *testing.T) {
	l := setup(t)
	l.s.cfg.IGDBClient, l.s.cfg.IGDBSecret = "test", "test"
	calls := 0
	l.s.client = &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
		body := `{"access_token":"test","expires_in":3600}`
		if r.URL.Host == "api.igdb.com" {
			calls++
			raw, _ := io.ReadAll(r.Body)
			if strings.Contains(string(raw), "double pack") || strings.Contains(string(raw), "2024") || strings.Contains(string(raw), "private") {
				t.Fatal("shared local filters")
			}
			if calls == 1 {
				body = `[{"name":"Monster Hunter Stories","platforms":[{"id":37,"name":"3DS"}],"cover":{"image_id":"old3ds"}}]`
			} else {
				if !strings.Contains(string(raw), `name ~ "Monster Hunter Stories"`) {
					t.Fatal("ignored alias")
				}
				body = `[{"name":"Monster Hunter Stories","platforms":[{"id":130,"name":"Switch"}],"first_release_date":1718323200,"cover":{"image_id":"switchPort"}}]`
			}
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	result := l.send(t, "a", "POST", "/api/v1/covers/search", m{"title": "Monster Hunter Stories 1+2 Double Pack", "query": "Monster Hunter Stories", "system": "sw", "year": 2024, "edition": "private"}, 200)["results"].([]any)
	if calls != 2 || len(result) != 2 || result[0].(m)["image"] != "switchPort" || !slices.Contains(result[0].(m)["flags"].([]any), any("title")) {
		t.Fatal("later Switch port not found", result)
	}
}
