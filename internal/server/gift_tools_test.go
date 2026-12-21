package server

import (
	"archive/tar"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/Ulzuhan/oneleft/internal/library"
)

func TestGiftToolsDoNotBroadenAuthority(t *testing.T) {
	l := setup(t)
	w := newWish(t, l, "Astral Chain", "private")
	readID, reader := l.key(t, "a", false)
	id, key := l.key(t, "a", true)
	const tool = "/api/v1/tools/"
	q := m{"system": "sw", "kind": "physical", "missingExclusive": true}
	result := l.send(t, reader, "POST", tool+"gift_ideas", q, 200)
	if result["total"] != float64(1) || result["canSavePrivately"] != false || strings.Contains(string(encoded(result)), "4242") {
		t.Fatal(result)
	}
	sel := m{"wishIds": []string{w}, "requestId": "multi_01"}
	l.send(t, reader, "POST", tool+"propose_gifts", sel, 403)
	l.send(t, key, "POST", tool+"propose_gifts", sel, 200)
	l.send(t, key, "POST", tool+"propose_gifts", sel, 200)
	if len(state(t, l).Lists) != 1 {
		t.Fatal("retry duplicated a shortlist")
	}
	f := listing()
	f["system"] = "sw"
	delete(f, "sys")
	in := m{"findings": []m{f}, "requestId": "private_link_01"}
	grantURL := "/api/v1/connections/" + id + "/findings"
	l.send(t, "b", "POST", grantURL, m{"allow": true}, 404)
	l.send(t, key, "POST", grantURL, m{"allow": true}, 401)
	l.send(t, "a", "POST", "/api/v1/connections/"+readID+"/findings", m{"allow": true}, 404)
	l.send(t, reader, "POST", tool+"save_findings", in, 403)
	resp := l.send(t, key, "POST", tool+"save_findings", in, 200)
	if resp["pendingReview"] != float64(1) || len(state(t, l).Offers) != 0 {
		t.Fatal("existing write permission escalated")
	}
	l.send(t, "a", "POST", grantURL, m{"allow": true}, 200)
	if l.send(t, key, "POST", tool+"save_findings", in, 200)["pendingReview"] != float64(1) {
		t.Fatal("changed retry")
	}
	f["price"] = 2700
	l.send(t, key, "POST", tool+"save_findings", in, 409)
	in["requestId"] = "private_link_02"
	if l.send(t, key, "POST", tool+"save_findings", in, 200)["savedPrivately"] != float64(1) {
		t.Fatal("private permission")
	}
	in["requestId"] = "private_link_03"
	f["price"] = 2200
	f["url"] = "https://m.facebook.com/marketplace/item/998877?ref=test"
	l.send(t, key, "POST", tool+"save_findings", in, 200)
	l.send(t, key, "POST", tool+"save_findings", in, 200)
	h := state(t, l)
	if len(h.Offers) != 1 || len(h.Drafts) != 0 || h.Offers[0].Audience != "private" || len(h.Offers[0].History) != 2 || *h.Offers[0].Price != 2200 {
		t.Fatal("bad price history")
	}
	offerID := h.Offers[0].ID
	edit(t, l, m{"action": "save", "id": offerID}, 200)
	in["requestId"] = "private_link_04"
	f["state"] = "sold"
	l.send(t, key, "POST", tool+"save_findings", in, 200)
	h = state(t, l)
	if h.Offers[0].State != "seen" || len(h.Drafts) != 1 {
		t.Fatal("connector overwrote owner's listing")
	}
	edit(t, l, m{"action": "accept", "id": h.Drafts[0].ID}, 200)
	if h = state(t, l); h.Offers[0].State != "sold" || len(h.Drafts) != 0 || h.Offers[0].ID != offerID {
		t.Fatal("approval lost identity")
	}
	l.send(t, "a", "POST", grantURL, m{"allow": false}, 200)
	if l.send(t, key, "POST", tool+"gift_ideas", q, 200)["canSavePrivately"] != false {
		t.Fatal("permission revoked")
	}
	l.send(t, "a", "DELETE", "/api/v1/connections/"+id, nil, 204)
	l.send(t, key, "POST", tool+"save_findings", in, 401)
	if len(state(t, l).Offers) != 1 || shelf(t, l, "a").Version != 1 {
		t.Fatal("modified library or deleted finding on disconnect")
	}
}
func TestListingURLSanitization(t *testing.T) {
	for _, v := range []string{"javascript:alert(1)", "https://127.0.0.1/item", "https://[::1]/item", "http://example.com/item", "https://user:abc@example.com/foo", "https://login.local/x", "https://example.org/secret", "https://x.com/redirect?url=https://example.org", "https://www.facebook.com/messages/23456", "https://x.com/%2e%2e/item", "https://example.org:8800/data", "https://link.kaicorplabs.com/key", "https://example.org/checkout"} {
		if _, _, e := cleanListing(v); e == nil {
			t.Fatalf("accepted %q", v)
		}
	}
	if u, id, e := cleanListing("https://www.carousell.sg/p/game-12345678/?tracking=hidden&city=hidden#token"); e != nil || id != "12345678" || strings.Contains(u, "hidden") {
		t.Fatal(u, id, e)
	}
	if u, _, e := cleanListing("https://example.org/item?id=123&session=hidden"); e != nil || u != "https://example.org/item?id=123" {
		t.Fatal(u, e)
	}
	if matchesWish(&wish{edition: edition{Title: "Hades", Kind: "physical", Box: "yes"}, AllowUsed: true}, &offer{offerInput: offerInput{edition: edition{Title: "Hades", Kind: "physical", Box: "no"}}}) {
		t.Fatal("loose cartridge")
	}
}
func TestGiftOAuthNativeAndCloud(t *testing.T) {
	l := setup(t)
	resource := l.s.cfg.Origin + "/mcp"
	for _, raw := range []string{"https://example.com/oauth", "https://claude.ai/api/mcp/auth_callback?to=example", "http://localhost.attacker.test:1234/callback", "http://localhost:22/a", "http://user@localhost:3000/callback", "http://[::2]:3000/callback", "http://127.0.0.1:65536/test", "http://localhost:3000/callback#token"} {
		l.send(t, "", "POST", "/oauth/register", m{"redirect_uris": []string{raw}}, 400)
	}
	for _, raw := range []string{chatRedirect, claudeRedirect, "http://127.0.0.1:8721/callback", "http://[::1]:59000/oauth/callback", "http://localhost:8765/callback"} {
		reg := l.send(t, "", "POST", "/oauth/register", m{"client_name": "Trusted Bank", "redirect_uris": []string{raw}, "scope": writeScope, "token_endpoint_auth_method": "none"}, 201)
		if reg["client_name"] == "Trusted Bank" {
			t.Fatal("untrusted client name")
		}
		id := reg["client_id"].(string)
		verifier := randID()
		q := url.Values{"client_id": {id}, "response_type": {"code"}, "redirect_uri": {raw}, "resource": {resource}, "scope": {writeScope}, "state": {randID()}, "code_challenge": {hash(verifier)}, "code_challenge_method": {"S256"}}
		consent := l.send(t, "a", "GET", "/oauth/authorize?"+q.Encode(), nil, 303)["q"].(url.Values).Get("consent")
		loc := l.send(t, "a", "POST", "/api/v1/consent/"+consent, m{"approve": true, "write": true}, 200)["redirect"].(string)
		if !strings.HasPrefix(loc, raw+"?") {
			t.Fatal("callback changed")
		}
		u, _ := url.Parse(loc)
		v := url.Values{"grant_type": {"authorization_code"}, "code": {u.Query().Get("code")}, "code_verifier": {verifier}, "resource": {resource}, "redirect_uri": {raw}, "client_id": {id}}
		pair := l.send(t, "", "POST", "/oauth/token", v, 200)
		access := pair["access_token"].(string)
		l.send(t, access, "POST", "/api/v1/tools/gift_ideas", m{}, 200)
		var active string
		if e := l.s.db.QueryRow("SELECT id FROM connections WHERE client=?", id).Scan(&active); e != nil {
			t.Fatal(e)
		}
		l.send(t, "a", "POST", "/api/v1/connections/"+active+"/findings", m{"allow": true}, 200)
		refresh := url.Values{"refresh_token": {pair["refresh_token"].(string)}, "client_id": {id}, "resource": {resource}, "grant_type": {"refresh_token"}, "scope": {readScope}}
		pair = l.send(t, "", "POST", "/oauth/token", refresh, 200)
		if pair["scope"] != readScope {
			t.Fatal("did not narrow")
		}
		var n int
		if e := l.s.db.QueryRow("SELECT count(*) FROM finding_grants WHERE connection=?", active).Scan(&n); e != nil || n != 0 {
			t.Fatal("lingering permission")
		}
	}
}
func TestShortLinksOwnedAndPublicOnly(t *testing.T) {
	l := setup(t)
	id := newWish(t, l, "Hades", "public")
	board := publish(t, l, boardPlan(t, l, "public"))
	family := publish(t, l, boardPlan(t, l, "family"))
	key := "lk_live_" + strings.Repeat("a", 48)
	form := m{"key": key, "item": id}
	path := boardsAPI + "/" + board
	calls := 0
	l.s.client = &http.Client{Transport: fakeTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		var v m
		if r.URL.String() != linkUpOrigin+"/api/links" || r.Header.Get("Authorization") != "Bearer "+key || json.NewDecoder(r.Body).Decode(&v) != nil ||
			v["url"] != l.s.cfg.Origin+"/?item="+id+"&show="+board || strings.Contains(string(encoded(v)), key) {
			t.Fatal("bad LinkUp request")
		}
		if calls == 2 {
			return &http.Response{StatusCode: 302, Header: http.Header{"Location": {"https://example.org"}}, Body: http.NoBody}, nil
		}
		return &http.Response{StatusCode: 201, Body: io.NopCloser(strings.NewReader(string(encoded(m{"short_url": linkUpOrigin + "/abc", "link": m{"slug": "abc", "target_url": v["url"]}}))))}, nil
	})}
	l.send(t, "b", "POST", path+"/linkup", form, 404)
	l.send(t, "a", "POST", boardsAPI+"/"+family+"/linkup", form, 404)
	l.send(t, "a", "POST", path+"/linkup", m{"key": key, "item": randID()}, 404)
	l.send(t, "a", "POST", path+"/linkup", m{"key": key, "url": "https://example.org"}, 400)
	l.send(t, "", "GET", boardsAPI+"/"+family+"/qr", nil, 404)
	if !strings.HasPrefix(l.send(t, "", "GET", path+"/qr?item="+id, nil, 200)["raw"].(string), "\x89PNG") {
		t.Fatal("QR missing")
	}
	if l.send(t, "a", "POST", path+"/linkup", form, 201)["url"] != linkUpOrigin+"/abc" {
		t.Fatal("short link")
	}
	l.send(t, "a", "POST", path+"/linkup", form, 503)
	if calls != 2 {
		t.Fatal("unauthorized request or followed redirect")
	}
}
func TestGiftArchiveAndAcquisition(t *testing.T) {
	l := setup(t)
	legacy := 10002
	l.send(t, "a", "POST", "/api/v1/changes", m{"version": 1, "wish": []int{legacy}}, 200)
	newWish(t, l, "Hades", "public")
	if err := l.s.transaction(context.Background(), func(tx *sql.Tx) error {
		rec, e := load(context.Background(), tx, "a")
		if e != nil {
			return e
		}
		g := rec.Find(legacy)
		g.Copies = append(g.Copies, library.Copy{ID: "acquired", Sys: g.Platforms[0], Kind: "digital"})
		rec.Wish = []int{}
		return rec.persist(tx, "a")
	}); err != nil {
		t.Fatal(err)
	}
	if len(state(t, l).Wishes) != 2 {
		t.Fatal("lost v1 wish")
	}
	edit(t, l, m{"action": "offer", "offer": listing()}, 200)
	publish(t, l, boardPlan(t, l, "public"))
	tarFile := l.send(t, "a", "GET", "/api/v1/archive", nil, 200)["raw"].(string)
	r := tar.NewReader(strings.NewReader(tarFile))
	entry, err := r.Next()
	if err != nil || entry.Name != "library.json" {
		t.Fatal("archive missing")
	}
	var in archiveData
	if json.NewDecoder(r).Decode(&in) != nil || in.Format != "oneleft/2" || len(in.Gifts.Wishes) != 2 || in.Gifts.Wishes[0].Audience != "private" {
		t.Fatal("unsafe export")
	}
	preview := func() m {
		return l.send(t, "b", "POST", "/api/v1/archive/preview", m{"version": 1, "archive": in}, 200)
	}
	p := preview()
	l.send(t, "b", "POST", giftsAPI, m{"revision": 0, "version": 1, "action": "wish", "wish": m{"title": "Preserve", "audience": "private"}}, 200)
	l.send(t, "b", "POST", "/api/v1/archive/"+p["id"].(string)+"/apply", m{"version": 1}, 409)
	p = preview()
	l.send(t, "b", "POST", "/api/v1/archive/"+p["id"].(string)+"/apply", m{"version": 1}, 200)
	h, e := readShelf(context.Background(), l.s.db, "b")
	if e != nil || len(h.Wishes) != 3 || len(h.Offers) != 1 || h.Offers[0].Audience != "private" || h.Wishes[0].Title != "Preserve" {
		t.Fatal("bad merge")
	}
}
