package server

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/Ulzuhan/oneleft/internal/library"
)

const toolURL = "/api/v1/tools/"
const taskURL = "/api/v1/tasks/"

func (l *lab) tool(t *testing.T, key, name string, q m) m {
	t.Helper()
	return l.send(t, key, "POST", toolURL+name, q, 200)
}
func (l *lab) request(t *testing.T, key, name string, q m) (string, m) {
	t.Helper()
	if q["requestId"] == nil {
		q["requestId"] = randID()
	}
	result := l.tool(t, key, name, q)
	id := result["id"].(string)
	if result["review_url"] != l.s.taskLink(id) || result["status"] != "pending" || result["proof"] != nil || result["preview"] != nil {
		t.Fatal("unsafe receipt")
	}
	if l.tool(t, key, name, q)["id"] != id {
		t.Fatal("non-idempotent retry")
	}
	path := taskURL + id
	l.send(t, key, "GET", path, nil, 401)
	l.send(t, "b", "GET", path, nil, 404)
	l.send(t, key, "POST", path, m{"approve": true}, 401)
	l.send(t, "a", "POST", path, m{"approve": true, "proof": "stale"}, 409)
	return id, l.send(t, "a", "GET", path, nil, 200)
}
func (l *lab) accept(t *testing.T, key, id string, v m) m {
	t.Helper()
	body := m{"approve": true, "proof": v["proof"]}
	result := l.send(t, "a", "POST", taskURL+id, body, 200)
	if result["status"] != "approved" || l.send(t, "a", "POST", taskURL+id, body, 200)["status"] != "approved" || l.tool(t, key, "proposal_status", m{"id": id})["status"] != "approved" {
		t.Fatal("approval or retry")
	}
	if l.send(t, "a", "GET", taskURL+id+"/status", nil, 200)["status"] != "approved" {
		t.Fatal("owner receipt")
	}
	l.send(t, "b", "GET", taskURL+id+"/status", nil, 404)
	l.send(t, key, "GET", taskURL+id+"/status", nil, 401)
	return result["summary"].(m)
}
func (l *lab) review(t *testing.T, key, name string, q m) m {
	t.Helper()
	id, v := l.request(t, key, name, q)
	return l.accept(t, key, id, v)
}

func TestAssistProfileBoundToAudienceAndProjection(t *testing.T) {
	l := setup(t)
	_, key := l.key(t, "a", true)
	_, other := l.key(t, "b", true)
	_, reader := l.key(t, "a", false)
	g := shelf(t, l, "a").Games[0]
	g.Copies = append(g.Copies, library.Copy{Sys: "sw", ID: "other", Kind: "digital", Edition: "hidden"})
	l.send(t, "a", "POST", "/api/v1/changes", m{"version": 1, "games": []library.Game{g}}, 200)
	newWish(t, l, "never shared", "private")
	newWish(t, l, "gift idea", "public")
	in := m{"operation": "create", "settings": m{"collection": "all", "label": "An example", "kind": "physical", "system": "sw", "allWishes": true, "alias": "testone", "details": true, "audience": "public"}}
	l.send(t, reader, "POST", toolURL+"propose_profile", in, 403)
	id, v := l.request(t, key, "propose_profile", in)
	l.send(t, other, "POST", toolURL+"proposal_status", m{"id": id}, 404)
	if len(l.tool(t, key, "profiles", m{})["profiles"].([]any)) != 0 {
		t.Fatal("published before approval")
	}
	if len(l.send(t, "a", "GET", "/api/v1/connections?review=4", nil, 200)["tasks"].([]any)) != 1 || l.send(t, "a", "GET", "/api/v1/connections?review=3", nil, 200)["tasks"] != nil {
		t.Fatal("old review compatibility")
	}
	in["settings"].(m)["kind"] = "digital"
	l.send(t, key, "POST", toolURL+"propose_profile", in, 409)
	newWish(t, l, "new entry", "public")
	l.send(t, "a", "POST", taskURL+id, m{"approve": true, "proof": v["proof"]}, 409)
	fresh := l.send(t, "a", "GET", taskURL+id, nil, 200)
	if fresh["proof"] == v["proof"] {
		t.Fatal("stale view accepted")
	}
	reply := l.accept(t, key, id, fresh)
	ref := reply["profileRef"].(string)
	public := reply["public"].(m)
	pub := strings.Split(public["url"].(string), "show=")[1]
	if pub == ref || !strings.Contains(public["qr"].(string), pub) {
		t.Fatal("QR address")
	}
	for _, path := range []string{pub, "@testone"} {
		data := l.send(t, "", "GET", boardsAPI+"/"+path, nil, 200)
		response := string(encoded(data))
		for _, leak := range []string{"hidden", "digital", "secret shop", "never shared", "4242", "do not share", "gift_holds", "photo"} {
			if strings.Contains(response, leak) {
				t.Fatal("unexpected disclosure", leak)
			}
		}
		if !strings.Contains(response, "new entry") || !strings.Contains(response, "physical") {
			t.Fatal("bad projection")
		}
	}
	if strings.Contains(l.send(t, "", "GET", "/api/v1/directory", nil, 200)["raw"].(string), pub) {
		t.Fatal("new profile was listed by default")
	}
	p := l.tool(t, reader, "profiles", m{"profileRef": ref})
	l.send(t, other, "POST", toolURL+"profiles", m{"profileRef": ref}, 404)
	q := m{"operation": "update", "revision": p["revision"], "profileRef": ref, "settings": m{"alias": "testtwo", "directory": true}}
	id, v = l.request(t, key, "propose_profile", q)
	if l.accept(t, key, id, v)["public"].(m)["url"] != public["url"] {
		t.Fatal("canonical URL changed")
	}
	l.send(t, "", "GET", boardsAPI+"/@testone", nil, 404)
	l.send(t, "", "GET", boardsAPI+"/@testtwo", nil, 200)
	if !strings.Contains(l.send(t, "", "GET", "/api/v1/directory", nil, 200)["raw"].(string), pub) {
		t.Fatal("missing directory opt-in")
	}
	l.send(t, key, "POST", toolURL+"propose_profile", m{"operation": "refresh", "requestId": randID(), "profileRef": ref, "revision": p["revision"]}, 409)
	p = l.tool(t, key, "profiles", m{"profileRef": ref})
	l.review(t, key, "propose_profile", m{"operation": "withdraw", "revision": p["revision"], "profileRef": ref})
	l.send(t, "", "GET", boardsAPI+"/"+pub, nil, 404)
	l.send(t, "", "GET", boardsAPI+"/"+pub+"/qr", nil, 404)
	l.send(t, "a", "POST", taskURL+id, m{"approve": true, "proof": v["proof"]}, 200)
	l.send(t, "", "GET", boardsAPI+"/"+pub, nil, 404)
	in["requestId"] = randID()
	l.send(t, key, "POST", toolURL+"propose_profile", in, 409)
}

func TestAssistFamilyAndRestrictedRights(t *testing.T) {
	l := setup(t)
	c, key := l.key(t, "a", true)
	_, second := l.key(t, "a", true)
	in := m{"operation": "create", "settings": m{"label": "Family", "audience": "family", "expires": now() + 1000, "collection": "all"}}
	result := l.review(t, key, "propose_profile", in)
	var address string
	if e := l.s.db.QueryRow("SELECT id FROM showcases WHERE audience='family'").Scan(&address); e != nil {
		t.Fatal(e)
	}
	pr := l.tool(t, key, "profiles", m{"profileRef": result["profileRef"]})
	if result["public"] != nil || pr["public"] != nil || strings.Contains(string(encoded(pr)), address) {
		t.Fatal("family URL exposed")
	}
	l.send(t, key, "POST", toolURL+"propose_profile", m{"operation": "linkup", "profileRef": pr["profileRef"], "requestId": randID(), "revision": pr["revision"]}, 403)
	for _, item := range []m{l.tool(t, key, "library_get", m{"id": 10001}), l.tool(t, key, "inventory_details", m{"gameId": 10001})} {
		for _, text := range []string{"29.95", "secret shop", "do not share"} {
			if strings.Contains(string(encoded(item)), text) {
				t.Fatal("ungranted private field")
			}
		}
	}
	q := m{"requestId": randID(), "operation": "edit", "games": []m{{"gameId": 10001, "note": "test"}}}
	l.send(t, key, "POST", toolURL+"propose_library_edit", q, 403)
	l.send(t, key, "POST", toolURL+"library_stats", m{"spending": true}, 403)
	l.send(t, key, "POST", toolURL+"gift_details", m{"section": "offers"}, 403)
	url := "/api/v1/connections/" + c + "/access"
	l.send(t, key, "POST", url, m{"notes": true}, 401)
	l.send(t, "b", "POST", url, m{"notes": true}, 404)
	l.send(t, "a", "POST", url, m{"notes": true, "money": true, "copies": true}, 200)
	if !strings.Contains(string(encoded(l.tool(t, key, "inventory_details", m{"gameId": 10001}))), "secret shop") {
		t.Fatal("missing grant")
	}
	l.send(t, second, "POST", toolURL+"library_stats", m{"spending": true}, 403)
	if l.tool(t, key, "library_stats", m{"spending": true})["totalCentsEUR"] != float64(2995) {
		t.Fatal("totals")
	}
	id, v := l.request(t, key, "propose_library_edit", q)
	previous := m{"notes": true, "money": true, "copies": true}
	l.send(t, "a", "POST", url, previous, 200)
	l.send(t, "a", "POST", url, m{"listings": true}, 409)
	if l.tool(t, key, "proposal_status", m{"id": id})["status"] != "pending" {
		t.Fatal("retry erased subsequent proposal")
	}
	l.send(t, "a", "POST", url, m{"expected": previous}, 200)
	l.send(t, "a", "POST", url, m{"expected": previous, "money": true, "notes": true, "listings": true}, 409)
	l.send(t, key, "POST", toolURL+"library_stats", m{"spending": true}, 403)
	if l.tool(t, key, "proposal_status", m{"id": id})["status"] != "cancelled" {
		t.Fatal("stale grants")
	}
	l.send(t, "a", "POST", taskURL+id, m{"approve": true, "proof": v["proof"]}, 409)
	id, _ = l.request(t, key, "propose_profile", m{"operation": "withdraw", "profileRef": pr["profileRef"], "revision": pr["revision"]})
	l.send(t, "a", "DELETE", "/api/v1/connections/"+c, nil, 204)
	l.send(t, "a", "GET", taskURL+id, nil, 404)
	l.send(t, key, "POST", toolURL+"capabilities", m{}, 401)
	l.send(t, "", "GET", boardsAPI+"/"+address, nil, 200)
}

func TestAssistInventoryAndGiftHistory(t *testing.T) {
	l := setup(t)
	id, key := l.key(t, "a", true)
	l.send(t, "a", "POST", "/api/v1/connections/"+id+"/access", m{"money": true, "copies": true, "listings": true}, 200)
	call := func(q m) m { return l.review(t, key, "propose_library_edit", q) }
	list := call(m{"operation": "list", "list": m{"label": "Cartuchos", "games": []int{10001}}})["listId"]
	call(m{"operation": "list", "list": m{"label": "Cartuchos 2", "listId": list, "position": 0}})
	if l.tool(t, key, "inventory_details", m{"listId": list})["total"] != float64(1) {
		t.Fatal("list")
	}
	call(m{"operation": "preferences", "preferences": m{"focus": "sw2", "pins": []int{}}})
	record := call(m{"operation": "edit", "games": []m{{"gameId": 10001, "hours": 9.5, "copies": []m{{"copyId": "first", "region": "ES", "priceEUR": "13.50"}}}}})
	if rec := shelf(t, l, "a"); rec.Games[0].Hrs != 9.5 || rec.Games[0].Copies[0].Region != "ES" || rec.Focus != "sw2" || len(rec.Pins) != 0 {
		t.Fatal("edits")
	}
	call(m{"operation": "undo", "historyId": record["undo"]})
	if rec := shelf(t, l, "a"); rec.Games[0].Hrs != 0 || rec.Games[0].Copies[0].Price != "29.95" {
		t.Fatal("undo")
	}
	ref := call(m{"operation": "share", "scope": list, "audience": "link"})["shareRef"]
	call(m{"operation": "refreshShare", "shareRef": ref})
	call(m{"operation": "deleteList", "list": m{"listId": list}})
	if len(l.tool(t, key, "library_summary", m{})["shares"].([]any)) != 0 {
		t.Fatal("share not withdrawn")
	}
	gifts := func(q m) m { return l.review(t, key, "propose_gift_edit", q) }
	wishID := gifts(m{"operation": "wish", "wish": m{"title": "Astral Chain", "system": "sw", "kind": "physical", "priority": true, "currency": "EUR", "budget": 4242, "allowUsed": true}})["id"]
	gifts(m{"operation": "wish", "id": wishID, "wish": m{"audience": "public", "highlight": true}})
	if !state(t, l).Wishes[0].Highlight || state(t, l).Wishes[0].Budget != 4242 {
		t.Fatal("wish patch")
	}
	f := listing()
	f["system"], f["title"] = "sw", "Astral Chain"
	delete(f, "sys")
	delete(f, "shipping")
	offer := gifts(m{"operation": "offer", "offer": f, "wishId": wishID})["id"]
	get := func() m {
		return l.tool(t, key, "gift_details", m{"section": "offers", "currency": "EUR"})["entries"].([]any)[0].(m)
	}
	if get()["total"] != nil {
		t.Fatal("unknown shipping treated as zero")
	}
	f["price"], f["fees"], f["shipping"] = 1000, 20, 30
	gifts(m{"operation": "offer", "id": offer, "offer": f, "wishId": wishID})
	if get()["total"] != float64(1050) {
		t.Fatal("total")
	}
	gifts(m{"operation": "connect", "id": offer, "wishId": wishID, "audience": "public"})
	gifts(m{"operation": "review", "id": offer, "state": "sold"})
	gifts(m{"operation": "wish", "id": wishID, "wish": m{"complete": true}})
	if v := state(t, l); v.Offers[0].Audience != "private" || len(v.Offers[0].History) != 3 || v.Wishes[0].Audience != "private" {
		t.Fatal("history")
	}
}
func testJPG(t *testing.T, w int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if e := jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, 24)), nil); e != nil {
		t.Fatal(e)
	}
	return buf.Bytes()
}
func dataJPEG(t *testing.T, w int) string {
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(testJPG(t, w))
}
func TestAssistCoverPreviewAndRecovery(t *testing.T) {
	l := setup(t)
	id, key := l.key(t, "a", true)
	otherID, other := l.key(t, "a", true)
	l.s.cfg.IGDBClient = "example"
	l.s.cfg.IGDBSecret = "secret"
	l.s.client = &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
		var body string
		switch r.URL.Host {
		case "id.twitch.tv":
			body = `{"access_token":"test","expires_in":3600}`
		case "api.igdb.com":
			q, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(q), `search "super mario odyssey"`) || strings.Contains(string(q), "secret shop") {
				t.Fatal("bad disclosure")
			}
			body = `[{"name":"Super Mario Odyssey","platforms":[{"id":508,"name":"Switch 2"}],"cover":{"image_id":"wrong"}},{"name":"Super Mario Odyssey","platforms":[{"id":130,"name":"Nintendo Switch"}],"first_release_date":1509062400,"release_dates":[{"platform":130,"release_region":1}],"cover":{"image_id":"right"}}]`
		case "images.igdb.com":
			if !strings.HasSuffix(r.URL.Path, "/right.jpg") || r.Header.Get("Authorization") != "" {
				t.Fatal("bad image URL")
			}
			body = string(testJPG(t, 22))
		default:
			t.Fatal("unexpected provider")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	lookup := m{"gameId": 10001, "system": "sw", "region": "PAL"}
	l.send(t, key, "POST", toolURL+"cover_search", lookup, 403)
	l.send(t, "a", "POST", "/api/v1/connections/"+id+"/access", m{"igdb": true}, 200)
	hits := l.tool(t, key, "cover_search", lookup)["candidates"].([]any)
	hit := hits[0].(m)
	if len(hits) != 2 || hit["image"] != nil || len(hit["flags"].([]any)) > 0 || !strings.Contains(string(encoded(hits[1])), "platform") {
		t.Fatal("wrong platform or region", hits)
	}
	intent := m{"requestId": randID(), "items": []m{{"gameId": 10001, "candidate": hit["candidate"]}}}
	l.send(t, other, "POST", toolURL+"propose_covers", intent, 403)
	l.send(t, "a", "POST", "/api/v1/connections/"+otherID+"/access", m{"igdb": true}, 200)
	l.send(t, other, "POST", toolURL+"propose_covers", intent, 404)
	task, v := l.request(t, key, "propose_covers", intent)
	if v["blocked"] != true {
		t.Fatal("missing preview not blocked")
	}
	path := taskURL + task
	l.send(t, "a", "POST", path+"/upload", m{"gameId": 10001}, 200)
	l.send(t, "a", "POST", path, m{"approve": true, "proof": v["proof"]}, 409)
	fresh := l.send(t, "a", "GET", path, nil, 200)
	l.send(t, "b", "GET", path+"/image/10001", nil, 404)
	l.accept(t, key, task, fresh)
	g := shelf(t, l, "a").Games[0]
	first := g.Cover
	if first == "" {
		t.Fatal("missing IGDB image")
	}
	publicID := artPage(t, l, true)
	if pageArt(t, l, publicID) == "" {
		t.Fatal("approved IGDB artwork should be available to a published page")
	}
	l.send(t, "a", "GET", first, nil, 200)
	l.send(t, "", "GET", first, nil, 401)
	l.send(t, key, "GET", first, nil, 401)
	l.send(t, key, "POST", toolURL+"propose_covers", m{"requestId": randID(), "items": []m{{"gameId": 10001, "upload": true}}}, 409)
	task, _ = l.request(t, key, "propose_covers", m{"items": []m{{"gameId": 10001, "upload": true, "replace": true}}})
	l.send(t, "a", "POST", taskURL+task+"/upload", m{"gameId": 10001, "image": dataJPEG(t, 26)}, 200)
	undo := l.accept(t, key, task, l.send(t, "a", "GET", taskURL+task, nil, 200))["undo"]
	l.send(t, "a", "GET", first, nil, 404)
	l.s.Sweep(t.Context())
	l.send(t, "", "GET", "/api/v1/artwork/"+pageArt(t, l, publicID), nil, 200)
	l.review(t, key, "propose_library_edit", m{"operation": "undo", "historyId": undo})
	l.send(t, "a", "GET", first, nil, 200)
	g = shelf(t, l, "a").Games[0]
	if g.Cover != first {
		t.Fatal("recovered wrong cover")
	}
	if strings.Contains(string(encoded(l.tool(t, key, "cover_status", m{"includeExisting": true}))), "/api/v1/photos") {
		t.Fatal("exposed private art")
	}
	l.s.Sweep(context.Background())
}
func TestAssistFilesRequireOptInAndResume(t *testing.T) {
	l := setup(t)
	id, key := l.key(t, "a", true)
	_, second := l.key(t, "a", true)
	upload := l.send(t, "a", "POST", "/api/v1/steam/preview", m{"version": 1, "games": []m{{"name": "Rain Game", "appid": 101}, {"name": "Red Game", "appid": 104}, {"name": "Blue Game", "appid": 105}}}, 200)
	files := "/api/v1/connections/" + id + "/files"
	input := m{"kind": "steam", "id": upload["id"]}
	if l.tool(t, key, "batch_status", m{})["total"] != float64(0) {
		t.Fatal("unassigned upload")
	}
	l.send(t, key, "POST", files, input, 401)
	l.send(t, "b", "POST", files, input, 404)
	ref := l.send(t, "a", "POST", files, input, 200)["fileRef"]
	l.send(t, second, "POST", toolURL+"batch_status", m{"fileRef": ref}, 404)
	result := l.tool(t, key, "batch_status", m{"fileRef": ref, "limit": 1, "offset": 1})
	if result["total"] != float64(3) || len(result["entries"].([]any)) != 1 {
		t.Fatal("bad file scope")
	}
	q := m{"kind": "steam", "fileRef": ref, "selected": []m{{"appid": 101, "target": 0}}}
	remaining := l.review(t, key, "propose_import", q)["remainingRef"]
	if l.tool(t, key, "propose_import", q)["status"] != "approved" {
		t.Fatal("lost result")
	}
	l.send(t, key, "POST", toolURL+"batch_status", m{"fileRef": ref}, 404)
	if l.tool(t, key, "batch_status", m{"fileRef": remaining})["total"] != float64(2) {
		t.Fatal("wrong remainder")
	}
	l.review(t, key, "propose_import", m{"kind": "steam", "fileRef": remaining, "includeClear": true})
	if l.tool(t, key, "library_summary", m{})["copies"] != float64(4) {
		t.Fatal("copied twice")
	}
	inputLib := library.New("offline")
	inputLib.Games[1].Copies = []library.Copy{{ID: "example", Sys: "sw", Kind: "digital", Price: "411.01", Store: "secret source"}}
	rec := shelf(t, l, "a")
	stage := l.send(t, "a", "POST", "/api/v1/archive/preview", m{"archive": m{"format": "oneleft/1", "library": inputLib}, "version": rec.Version}, 200)
	plan := l.send(t, "a", "POST", files, m{"kind": "restore", "id": stage["id"]}, 200)["fileRef"]
	details := string(encoded(l.tool(t, key, "batch_status", m{"fileRef": plan})))
	if strings.Contains(details, "secret") || strings.Contains(details, "411.01") || !strings.Contains(details, "after") {
		t.Fatal("archive data disclosure")
	}
	l.review(t, key, "propose_import", m{"kind": "restore", "fileRef": plan})
	rec = shelf(t, l, "a")
	if _, n := copyCount(&rec.Library); n != 5 || rec.Games[0].Note != "do not share" {
		t.Fatal("restore changed existing entries")
	}
}

func TestAssistLinkUpOnceAndExpiredTasks(t *testing.T) {
	l := setup(t)
	_, key := l.key(t, "a", true)
	board := publish(t, l, boardPlan(t, l, "public"))
	p := l.tool(t, key, "profiles", m{"profileRef": boardRef(board)})
	id, v := l.request(t, key, "propose_profile", m{"operation": "linkup", "profileRef": p["profileRef"], "revision": p["revision"]})
	calls := 0
	l.s.client = &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.String() != linkUpOrigin+"/api/links" {
			t.Fatal("unknown destination")
		}
		b, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(b), "?show="+board) || strings.Contains(string(b), "lk_live_") {
			t.Fatal("bad target")
		}
		reply := m{"short_url": linkUpOrigin + "/hello", "link": m{"slug": "hello", "target_url": l.s.cfg.Origin + "/?show=" + board}}
		return &http.Response{StatusCode: 201, Body: io.NopCloser(bytes.NewReader(encoded(reply)))}, nil
	})}
	body := m{"approve": true, "proof": v["proof"], "key": "lk_live_" + strings.Repeat("b", 48)}
	for range 2 {
		l.send(t, "a", "POST", taskURL+id, body, 200)
	}
	if calls != 1 {
		t.Fatal("repeated link")
	}
	result := l.tool(t, key, "proposal_status", m{"id": id})
	if !strings.Contains(string(encoded(result)), linkUpOrigin+"/hello") || strings.Contains(string(encoded(result)), "lk_live_") {
		t.Fatal("credential exposure")
	}
	id, _ = l.request(t, key, "propose_profile", m{"operation": "refresh", "profileRef": p["profileRef"], "revision": p["revision"]})
	if _, e := l.s.db.Exec("UPDATE assistant_tasks SET expires=? WHERE id=?", now()-1, id); e != nil {
		t.Fatal(e)
	}
	l.s.Sweep(context.Background())
	if l.tool(t, key, "proposal_status", m{"id": id})["status"] != "expired" {
		t.Fatal("expiry")
	}
	l.send(t, "a", "GET", taskURL+id, nil, 409)
	var wiped bool
	if e := l.s.db.QueryRow("SELECT payload IS NULL FROM assistant_tasks WHERE id=?", id).Scan(&wiped); e != nil || !wiped {
		t.Fatal("expired payload retained")
	}
}
func TestAssistSplitMergeAndReviewQueue(t *testing.T) {
	l := setup(t)
	_, key := l.key(t, "a", true)
	first := library.Game{ID: 100000, Name: "Solar rover", State: "playing", Hrs: 5, Platforms: []string{"sw"}, Genre: "rpg", Copies: []library.Copy{{ID: "X", Kind: "physical", Sys: "sw"}, {ID: "Y", Kind: "digital", Sys: "sw"}}}
	l.send(t, "a", "POST", "/api/v1/changes", m{"version": 1, "games": []library.Game{first}}, 200)
	q := m{"operation": "move", "from": 100000, "copyId": "Y", "title": "Separate edition"}
	to := l.review(t, key, "propose_library_edit", q)["target"]
	l.review(t, key, "propose_library_edit", m{"operation": "merge", "from": to, "to": 100000})
	rec := shelf(t, l, "a")
	if len(rec.Find(100000).Copies) != 2 || rec.Find(100000).Hrs != 5 {
		t.Fatal("moved copy or progress lost")
	}
	ch := l.tool(t, key, "console_challenge", m{"system": "sw"})
	audit := l.tool(t, key, "exclusive_catalog", m{"system": "sw"})
	for _, o := range []int{0, 1, 1000} {
		page := l.tool(t, key, "console_challenge", m{"system": "sw", "limit": 1, "offset": o})
		if page["achieved"] != false || page["owned"] != ch["owned"] || page["missingTotal"] != ch["missingTotal"] || page["hasMore"] != (o < 2) {
			t.Fatal("challenge totals vary by page")
		}
		rows := page["missing"].([]any)
		if o < 2 && (len(rows) != 1 || !bytes.Equal(encoded(rows[0]), encoded(ch["missing"].([]any)[o]))) || o == 1000 && len(rows) != 0 {
			t.Fatal("incorrect missing page")
		}
	}
	if audit["reference"] != "https://nswitchex.com/es/#all-time-exclusives" || audit["completeCatalogue"] != false || audit["reviewed"] != ch["total"] || audit["pending"] != ch["pendingReview"] || audit["pending"].(float64) != 0 || audit["overlap"] != float64(310) || audit["reviewed"] != float64(269) {
		t.Fatal("coverage conflated")
	}
	got := l.send(t, "a", "POST", "/api/v1/catalogue/review", m{"system": "sw", "limit": 1}, 200)
	if len(got["entries"].([]any)) != 0 || got["confirmed"] != false || got["completeCatalogue"] != false {
		t.Fatal("reviewed overlap is not an entire catalogue")
	}
	got = l.send(t, "a", "POST", "/api/v1/catalogue/review", m{"system": "ps4", "limit": 1}, 200)
	if len(got["entries"].([]any)) != 1 || got["confirmed"] != false {
		t.Fatal("queue")
	}
	if l.tool(t, key, "exclusive_catalog", m{"system": "c128"})["compared"] != false {
		t.Fatal("unmapped platform")
	}
}
func TestAssistPublicDeltas(t *testing.T) {
	a := publicEdition{Title: "One", Sys: "sw", Kind: "physical", Barcode: "1111"}
	b := a
	b.Edition = "Special"
	c := a
	c.Barcode = ""
	v := showcase{Owned: []publicEdition{a, b}, Wishes: []idea{{ID: "gift", Offers: []publicOffer{{ID: "one", URL: "https://example.org/one"}}}}}
	n := showcase{Owned: []publicEdition{b, c}, Wishes: []idea{{ID: "gift", Offers: []publicOffer{{ID: "one", URL: "https://example.org/two"}, {ID: "two", URL: "https://example.org/three"}}}}}
	diff := compareViews(v, n)
	for k, want := range map[string][3]int{"title": {0, 0, 0}, "copy": {0, 0, 1}, "wish": {0, 0, 0}, "offer": {1, 0, 1}} {
		d := diff[k].(m)
		if d["added"] != want[0] || d["removed"] != want[1] || d["updated"] != want[2] {
			t.Errorf("bad change count for %s", k)
		}
	}
	if len(newlyVisibleLinks(v, n)) != 2 || len(newlyVisibleLinks(v, v)) != 0 {
		t.Fatal("wrong public links")
	}
}
func TestProfileDoesNotWidenInAnotherTab(t *testing.T) {
	l := setup(t)
	form := boardPlan(t, l, "public")
	p := form["plan"].(m)
	p["system"] = "sw"
	p["kind"] = "physical"
	p["unlisted"] = true
	id := publish(t, l, form)
	seen := l.send(t, "a", "GET", giftsAPI, nil, 200)["boards"].([]any)[0].(m)
	rev := seen["base"].(string)
	if rev == "" {
		t.Fatal("owner lacks revision")
	}
	legacy := boardPlan(t, l, "public")
	legacy["plan"].(m)["id"] = id
	l.send(t, "a", "POST", boardsAPI, legacy, 409)
	p["id"] = id
	p["label"] = "New"
	delete(form, "proof")
	form["base"] = rev
	if got := publish(t, l, form); got != id {
		t.Fatal("lost address")
	}
	legacy["base"] = rev
	l.send(t, "a", "POST", boardsAPI, legacy, 409)
	public := string(encoded(l.send(t, "", "GET", boardsAPI+"/"+id, nil, 200)))
	if strings.Contains(public, rev) || strings.Contains(public, `"base"`) {
		t.Fatal("leaked owner revision")
	}
}
