package server

import (
	"context"
	"net/url"
	"strings"
	"testing"
)

func TestCollectionJourney(t *testing.T) {
	l := setup(t)
	_, key := l.key(t, "b", true)
	_, other := l.key(t, "a", true)
	const tools = "/api/v1/tools/"
	const cmd = tools + "propose_change"
	propose := func(a m) m { return l.send(t, key, "POST", cmd, a, 200) }
	approve := func(a m) {
		t.Helper()
		pending := propose(a)
		if pending["status"] != "pending" {
			t.Fatal(pending["status"])
		}
		id := pending["id"].(string)
		l.send(t, "b", "POST", "/api/v1/proposals/"+id, m{"approve": true}, 200)
		if result := propose(a); result["id"] != id || result["status"] != "approved" || result["requires_user_confirmation"] != false {
			t.Fatal("request replay duplicated a committed change")
		}
	}
	steam := m{"op": "import_steam", "requestId": "steam-0001", "steam": []m{{"appid": 1145360, "name": "Hades", "playtime_forever": 155, "target": 10041}}}
	approve(steam)
	l.send(t, key, "POST", cmd, m{"op": "import_steam", "requestId": "steam-0002", "steam": steam["steam"]}, 409)
	l.send(t, key, "POST", cmd, m{"op": "add_copy", "gameId": 10041, "system": "sw", "kind": "physical", "requestId": "steam-0001"}, 409)
	approve(m{"op": "add_copy", "gameId": 10041, "system": "sw", "kind": "physical", "requestId": "switch-001"})
	info := l.send(t, key, "POST", tools+"library_get", m{"id": 10041}, 200)
	if len(info["copies"].([]any)) != 2 || info["exclusive"] != false {
		t.Fatal("same title on both systems")
	}
	copyID := info["copies"].([]any)[1].(map[string]any)["id"]
	approve(m{"op": "edit_copy", "gameId": 10041, "copyId": copyID, "condition": "mint", "edition": "EU", "requestId": "edition-001"})
	summary := func() m { return l.send(t, key, "POST", tools+"library_summary", m{}, 200) }
	if v := summary(); v["games"] != float64(1) || v["copies"] != float64(2) {
		t.Fatal("double counted a title")
	}
	l.send(t, key, "POST", cmd, m{"op": "share_titles", "system": "sw", "ids": []int{10041, 10041}}, 400)
	l.send(t, key, "POST", cmd, m{"op": "share_titles", "system": "sw", "ids": []int{10041}, "enabled": true}, 400)
	l.send(t, key, "POST", cmd, m{"op": "share_titles", "system": "sw", "ids": []int{10041, 10012}}, 400)
	share := m{"op": "share_titles", "requestId": "shared-001", "ids": []int{10041}, "system": "sw"}
	propose(share)
	if len(summary()["shares"].([]any)) != 0 {
		t.Fatal("share before approval")
	}
	approve(share)
	shares := summary()["shares"].([]any)
	ref := shares[0].(map[string]any)["shareRef"].(string)
	var id string
	if e := l.s.db.QueryRow("SELECT id FROM shares WHERE owner='b'").Scan(&id); e != nil {
		t.Fatal(e)
	}
	if strings.Contains(string(encoded(shares)), id) || ref == id {
		t.Fatal("returned a private URL")
	}
	path := "/api/v1/shares/" + id
	visitor := string(encoded(l.send(t, "", "GET", path, nil, 200)))
	if !strings.Contains(visitor, "Hades") || strings.Contains(visitor, "EU") || strings.Contains(visitor, "1145360") || strings.Contains(visitor, "Steam") {
		t.Fatal("snapshot")
	}
	revoke := m{"op": "revoke_share", "shareRef": ref, "requestId": "unshare-001"}
	l.send(t, other, "POST", cmd, revoke, 404)
	approve(revoke)
	l.send(t, "", "GET", path, nil, 404)
	if len(summary()["shares"].([]any)) != 0 {
		t.Fatal("revoke failed")
	}
	approve(m{"op": "remove_copy", "gameId": 10041, "copyId": copyID, "requestId": "remove-001"})
	if v := summary(); v["games"] != float64(1) || v["copies"] != float64(1) {
		t.Fatal("removal touched Steam")
	}
}
func TestLocalReconnect(t *testing.T) {
	l := setup(t)
	s := l.s
	login := func(write bool) string {
		verifier := randID()
		resource := s.cfg.Origin + "/mcp"
		q := url.Values{"client_id": {browserClient}, "response_type": {"code"}, "redirect_uri": {s.callback()}, "scope": {writeScope}, "state": {randID()}, "resource": {resource}, "code_challenge": {hash(verifier)}, "code_challenge_method": {"S256"}}
		id := l.send(t, "a", "GET", "/oauth/authorize?"+q.Encode(), nil, 303)["q"].(url.Values).Get("consent")
		redirect := l.send(t, "a", "POST", "/api/v1/consent/"+id, m{"approve": true, "write": write}, 200)
		u, e := url.Parse(redirect["redirect"].(string))
		if e != nil {
			t.Fatal(e)
		}
		form := url.Values{"grant_type": {"authorization_code"}, "client_id": {browserClient}, "redirect_uri": {s.callback()}, "code": {u.Query().Get("code")}, "resource": {resource}, "code_verifier": {verifier}}
		token := l.send(t, "", "POST", "/oauth/token", form, 200)
		if token["refresh_token"] != nil {
			t.Fatal("local client received refresh")
		}
		return token["access_token"].(string)
	}
	first := login(true)
	_, key := l.key(t, "a", true)
	l.send(t, first, "POST", "/api/v1/tools/propose_change", m{"op": "progress", "gameId": 10001, "hours": 1}, 200)
	second := login(false)
	l.send(t, first, "POST", "/api/v1/tools/library_summary", m{}, 401)
	l.send(t, second, "POST", "/api/v1/tools/propose_change", m{"op": "progress", "gameId": 10001, "hours": 2}, 403)
	l.send(t, key, "POST", "/api/v1/tools/library_summary", m{}, 200)
	if p := l.send(t, "a", "GET", "/api/v1/connections", nil, 200)["proposals"].([]any); len(p) != 0 {
		t.Fatal("old permission survived")
	}
}
func TestMembershipWithdrawal(t *testing.T) {
	l := setup(t)
	_, key := l.key(t, "a", true)
	_, other := l.key(t, "b", true)
	id := l.send(t, "a", "POST", "/api/v1/shares", m{"scope": "profile", "version": 1, "audience": "link"}, 201)["id"].(string)
	ctx := context.Background()
	if e := l.s.withdraw(ctx, "a", []byte("old")); e != errUnauthorized {
		t.Fatal(e)
	}
	l.send(t, key, "POST", "/api/v1/tools/library_summary", m{}, 200)
	if e := l.s.withdraw(ctx, "a", []byte("test")); e != errUnauthorized {
		t.Fatal(e)
	}
	l.send(t, "a", "GET", "/api/v1/library", nil, 401)
	l.send(t, key, "POST", "/api/v1/tools/library_summary", m{}, 401)
	l.send(t, "", "GET", "/api/v1/shares/"+id, nil, 404)
	l.send(t, other, "POST", "/api/v1/tools/library_summary", m{}, 200)
	if rec, e := load(ctx, l.s.db, "a"); e != nil || len(rec.Games[0].Copies) != 1 {
		t.Fatal("withdrawal changed collection")
	}
}
