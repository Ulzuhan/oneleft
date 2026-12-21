package server

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Ulzuhan/oneleft/internal/library"
)

type lab struct {
	s       *Server
	cookies map[string]string
}

func setup(t *testing.T) *lab {
	t.Helper()
	db, e := sql.Open("sqlite", ":memory:")
	if e != nil {
		t.Fatal(e)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	if _, e = db.Exec(schema); e != nil {
		t.Fatal(e)
	}
	s := &Server{igdbSlots: make(chan struct{}, 6), cfg: Config{Origin: "http://127.0.0.1:4750", BuildVersion: "1.2.3-test"}, db: db, mux: http.NewServeMux(), limited: map[string]window{}}
	s.routes(fstest.MapFS{})
	l := &lab{s: s, cookies: map[string]string{}}
	for _, name := range []string{"a", "b"} {
		l.cookies[name] = randID()
		v := library.New(name)
		if name == "a" {
			v.Games[0].Copies = []library.Copy{{ID: "first", Kind: "physical", Sys: "sw", Condition: "good", Price: "29.95", Store: "secret shop"}}
			v.Games[0].Note = "do not share"
			v.Games[0].Review = "my review"
			v.Pins = []int{10001}
		}
		if _, e = db.Exec("INSERT INTO owners(owner,collection,authorization,checked) VALUES(?,?,?,?)", name, encoded(v), []byte("test"), now()); e != nil {
			t.Fatal(e)
		}
		if _, e = db.Exec("INSERT INTO sessions VALUES (?,?,?)", hash(l.cookies[name]), name, now()+3600); e != nil {
			t.Fatal(e)
		}
	}
	return l
}
func (l *lab) send(t *testing.T, actor, method, path string, body any, want int) m {
	t.Helper()
	var r *http.Request
	if v, ok := body.(url.Values); ok {
		r = httptest.NewRequest(method, l.s.cfg.Origin+path, strings.NewReader(v.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		r = httptest.NewRequest(method, l.s.cfg.Origin+path, bytes.NewReader(encoded(body)))
		r.Header.Set("Content-Type", "application/json")
	}
	if sid, ok := l.cookies[actor]; ok {
		r.AddCookie(&http.Cookie{Name: l.s.cookieName("session"), Value: sid})
		r.Header.Set("Origin", l.s.cfg.Origin)
		r.Header.Set("X-Kai-Session", hash("api/"+sid))
	} else if actor != "" {
		r.Header.Set("Authorization", "Bearer "+actor)
	}
	out := httptest.NewRecorder()
	l.s.ServeHTTP(out, r)
	if out.Code != want {
		t.Fatalf("%s %s got %d expected %d", method, strings.Split(path, "?")[0], out.Code, want)
	}
	if want == 303 {
		u, e := url.Parse(out.Header().Get("Location"))
		if e != nil {
			t.Fatal(e)
		}
		return m{"q": u.Query()}
	}
	var result m
	if out.Body.Len() > 0 {
		if json.Unmarshal(out.Body.Bytes(), &result) != nil {
			return m{"raw": out.Body.String()}
		}
	}
	return result
}
func (l *lab) key(t *testing.T, actor string, write bool) (string, string) {
	v := l.send(t, actor, "POST", "/api/v1/connections", m{"name": "Test", "write": write, "days": 7}, 201)
	return v["id"].(string), v["token"].(string)
}
func TestIsolatedShares(t *testing.T) {
	l := setup(t)
	for _, aud := range []string{"invite", "link", "public"} {
		body := m{"scope": "profile", "version": 1, "audience": aud, "reviews": false}
		if aud == "invite" {
			body["invite"] = handle("b")
		}
		info := l.send(t, "a", "POST", "/api/v1/shares", body, 201)
		path := "/api/v1/shares/" + info["id"].(string)
		if aud == "invite" {
			l.send(t, "", "GET", path, nil, 401)
		} else {
			l.send(t, "", "GET", path, nil, 200)
		}
		result := string(encoded(l.send(t, "b", "GET", path, nil, 200)))
		if !strings.Contains(result, "Odyssey") {
			t.Fatal("missing selected title")
		}
		for _, term := range []string{"29.95", "secret", "do not share", "my review", "copies", "store", "note", "ARMS"} {
			if strings.Contains(result, term) {
				t.Fatalf("private field %s", term)
			}
		}
		dir := l.send(t, "", "GET", "/api/v1/directory", nil, 200)
		if strings.Contains(dir["raw"].(string), info["id"].(string)) != (aud == "public") {
			t.Fatal("directory projection")
		}
		l.send(t, "b", "DELETE", path, nil, 404)
		l.send(t, "a", "DELETE", path, nil, 204)
		l.send(t, "", "GET", path, nil, 404)
	}
	l.send(t, "a", "POST", "/api/v1/shares", m{"scope": "sys-ps5", "version": 1, "audience": "public", "ids": []int{10001}}, 400)
}
func TestOAuthBinding(t *testing.T) {
	l := setup(t)
	s := l.s
	resource := s.cfg.Origin + "/mcp"
	verifier := randID()
	query := url.Values{"client_id": {openAIClient}, "response_type": {"code"}, "redirect_uri": {chatRedirect}, "scope": {writeScope}, "state": {randID()}, "resource": {resource}, "code_challenge": {hash(verifier)}, "code_challenge_method": {"S256"}}
	consent := func() url.Values {
		id := l.send(t, "a", "GET", "/oauth/authorize?"+query.Encode(), nil, 303)["q"].(url.Values).Get("consent")
		path := "/api/v1/consent/" + id
		l.send(t, "b", "POST", path, m{"approve": true}, 404)
		dest := l.send(t, "a", "POST", path, m{"approve": true, "write": false}, 200)["redirect"].(string)
		u, e := url.Parse(dest)
		if e != nil {
			t.Fatal(e)
		}
		q := u.Query()
		if q.Get("state") != query.Get("state") || q.Get("iss") != s.cfg.Origin || q.Get("code") == "" {
			t.Fatal("callback")
		}
		return url.Values{"code": {q.Get("code")}, "code_verifier": {verifier}, "client_id": {openAIClient}, "redirect_uri": {chatRedirect}, "resource": {resource}, "grant_type": {"authorization_code"}}
	}
	query.Set("redirect_uri", "https://example.org")
	l.send(t, "a", "GET", "/oauth/authorize?"+query.Encode(), nil, 400)
	query.Set("redirect_uri", chatRedirect)
	broken := consent()
	broken.Set("code_verifier", randID())
	l.send(t, "", "POST", "/oauth/token", broken, 400)
	form := consent()
	form.Set("resource", s.cfg.Origin+"/wrong")
	l.send(t, "", "POST", "/oauth/token", form, 400)
	form.Set("resource", resource)
	pair := l.send(t, "", "POST", "/oauth/token", form, 200)
	l.send(t, "", "POST", "/oauth/token", form, 400)
	if pair["scope"] != readScope {
		t.Fatal("consent escalation")
	}
	refresh := url.Values{"refresh_token": {pair["refresh_token"].(string)}, "client_id": {openAIClient}, "resource": {resource}, "grant_type": {"refresh_token"}, "scope": {writeScope}}
	l.send(t, "", "POST", "/oauth/token", refresh, 400)
	refresh.Del("scope")
	next := l.send(t, "", "POST", "/oauth/token", refresh, 200)
	l.send(t, "", "POST", "/oauth/token", refresh, 400)
	l.send(t, pair["access_token"].(string), "POST", "/api/v1/tools/library_summary", m{}, 401)
	l.send(t, next["access_token"].(string), "POST", "/api/v1/tools/library_summary", m{}, 200)
	l.send(t, "", "POST", "/oauth/revoke", url.Values{"client_id": {openAIClient}, "token": {next["refresh_token"].(string)}}, 200)
	l.send(t, next["access_token"].(string), "POST", "/api/v1/tools/library_summary", m{}, 401)
}
func TestProposals(t *testing.T) {
	l := setup(t)
	id, key := l.key(t, "a", true)
	_, other := l.key(t, "b", true)
	_, read := l.key(t, "a", false)
	cmd := "/api/v1/tools/propose_change"
	action := m{"op": "add_copy", "gameId": 10012, "system": "sw", "kind": "physical"}
	l.send(t, read, "POST", cmd, action, 403)
	l.send(t, "a", "POST", cmd, action, 401)
	result := l.send(t, key, "POST", cmd, action, 200)
	if again := l.send(t, key, "POST", cmd, action, 200); again["id"] != result["id"] {
		t.Fatal("replayed proposal")
	}
	path := "/api/v1/proposals/" + result["id"].(string)
	l.send(t, "b", "POST", path, m{"approve": true}, 404)
	l.send(t, other, "POST", "/api/v1/tools/proposal_status", m{"id": result["id"]}, 404)
	l.send(t, "a", "POST", "/api/v1/changes", m{"version": 1, "bio": "update"}, 200)
	l.send(t, "a", "POST", path, m{"approve": true}, 409)
	l.send(t, "a", "POST", path, m{"approve": false}, 200)
	fresh := l.send(t, key, "POST", cmd, action, 200)
	path = "/api/v1/proposals/" + fresh["id"].(string)
	l.send(t, "a", "POST", path, m{"approve": true}, 200)
	l.send(t, "a", "POST", path, m{"approve": true}, 404)
	if n := l.send(t, key, "POST", "/api/v1/tools/library_summary", m{}, 200)["games"]; n != float64(2) {
		t.Fatal(n)
	}
	if n := l.send(t, other, "POST", "/api/v1/tools/library_summary", m{}, 200)["games"]; n != float64(0) {
		t.Fatal(n)
	}
	l.send(t, "b", "DELETE", "/api/v1/connections/"+id, nil, 404)
	l.send(t, "a", "DELETE", "/api/v1/connections/"+id, nil, 204)
	l.send(t, key, "POST", cmd, action, 401)
}

type bearer string

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+string(b))
	return http.DefaultTransport.RoundTrip(r)
}
func TestRealMCPClient(t *testing.T) {
	l := setup(t)
	server := httptest.NewUnstartedServer(l.s)
	defer server.Close()
	l.s.cfg.Origin = "http://" + server.Listener.Addr().String()
	server.Start()
	for _, write := range []bool{true, false} {
		id, key := l.key(t, "a", write)
		ctx := context.Background()
		tr := &mcp.StreamableClientTransport{Endpoint: server.URL + "/mcp", HTTPClient: &http.Client{Transport: bearer(key)}}
		session, e := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, tr, nil)
		if e != nil {
			t.Fatal(e)
		}
		defer session.Close()
		info := session.InitializeResult().ServerInfo
		if info == nil || info.Name != "game-library" || info.Title != "OneLeft" || info.Version != "1.2.3-test" {
			t.Fatal("MCP must preserve its identifier and advertise the product title")
		}
		tools, e := session.ListTools(ctx, nil)
		if e != nil {
			t.Fatal(e)
		}
		readNames := strings.Fields("platform_search check_copy library_summary library_search library_get console_challenge gift_ideas capabilities profiles exclusive_catalog cover_status cover_search gift_details inventory_details library_stats batch_status")
		writeNames := strings.Fields("propose_gifts save_findings propose_change proposal_status propose_profile propose_covers propose_gift_edit propose_library_edit propose_import")
		expected := slices.Clone(readNames)
		if write {
			expected = append(expected, writeNames...)
		}
		for _, tool := range tools.Tools {
			pos := slices.Index(expected, tool.Name)
			if pos < 0 || tool.Annotations == nil || tool.Annotations.ReadOnlyHint != slices.Contains(readNames, tool.Name) {
				t.Fatalf("unexpected tool or permissions %s", tool.Name)
			}
			expected = slices.Delete(expected, pos, pos+1)
		}
		if len(expected) != 0 {
			t.Fatalf("missing %v", expected)
		}
		for name, params := range map[string]m{"capabilities": {}, "profiles": {}, "exclusive_catalog": {"system": "sw"}, "cover_status": {}, "inventory_details": {"gameId": 10001}, "library_stats": {}, "gift_details": {}, "batch_status": {}, "gift_ideas": {}, "library_summary": {}, "library_search": {"query": "Odyssey"}, "library_get": {"id": 10001}, "console_challenge": {"system": "sw"}, "platform_search": {"query": "NS2"}, "check_copy": {"gameId": 10001, "kind": "physical", "system": "sw"}} {
			out, err := session.CallTool(ctx, &mcp.CallToolParams{Name: name, Arguments: params})
			if err != nil {
				t.Fatal(err)
			}
			if out.IsError || out.StructuredContent == nil {
				t.Fatalf("empty result %v", out.Content)
			}
			raw := string(encoded(out.StructuredContent))
			if strings.Contains(raw, "secret shop") || strings.Contains(raw, "do not share") || strings.Contains(raw, "29.95") {
				t.Fatal("MCP overshared")
			}
		}
		if write {
			wishID := newWish(t, l, "Hades", "private")
			f := listing()
			f["system"] = "sw"
			delete(f, "sys")
			for _, trial := range []struct {
				name string
				args m
				key  string
			}{
				{"propose_profile", m{"requestId": "sdk-board", "operation": "create", "settings": m{"audience": "public", "label": "My games", "collection": "all", "directory": false, "system": "sw", "kind": "physical"}}, "review_url"},
				{"propose_covers", m{"requestId": "sdk-covers", "items": []m{{"gameId": 10001, "upload": true}}}, "review_url"},
				{"propose_library_edit", m{"requestId": "sdk-edit", "operation": "edit", "games": []m{{"gameId": 10001, "favorite": true}}}, "review_url"},
				{"propose_gift_edit", m{"requestId": "sdk-new-wish", "operation": "wish", "wish": m{"title": "Dream game", "priority": true}}, "review_url"},
				{"save_findings", m{"requestId": "sdk-draft", "findings": []m{f}}, "pendingReview"},
				{"propose_gifts", m{"requestId": "sdk-gifts", "wishIds": []string{wishID}}, "private_selection"},
			} {
				out, e := session.CallTool(ctx, &mcp.CallToolParams{Name: trial.name, Arguments: trial.args})
				if e != nil || out.IsError || !strings.Contains(string(encoded(out.StructuredContent)), trial.key) {
					t.Fatalf("%s failed: %v %v", trial.name, out, e)
				}
			}
			if h := state(t, l); len(h.Lists) != 1 || len(h.Drafts) != 1 || len(h.Offers) != 0 {
				t.Fatal("unexpected authority")
			}
			out, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "propose_change", Arguments: m{"op": "progress", "gameId": 10001, "hours": 25}})
			if err != nil || out.IsError || !strings.Contains(string(encoded(out.StructuredContent)), "pending") {
				t.Fatal("MCP write proposal", err)
			}
		}
		l.send(t, "a", "DELETE", "/api/v1/connections/"+id, nil, 204)
		res, e := tr.HTTPClient.Post(tr.Endpoint, "application/json", strings.NewReader("{}"))
		if e != nil {
			t.Fatal(e)
		}
		io.Copy(io.Discard, res.Body)
		res.Body.Close()
		if res.StatusCode != 401 {
			t.Fatal(res.Status)
		}
	}
}
func TestClientCancellationAndTimeout(t *testing.T) {
	for _, tc := range []struct {
		cause error
		want  int
	}{{context.Canceled, 499}, {context.DeadlineExceeded, http.StatusGatewayTimeout}} {
		rec := httptest.NewRecorder()
		bad(rec, tc.cause)
		if rec.Code != tc.want || tc.cause == context.Canceled && rec.Body.Len() != 0 {
			t.Fatalf("unexpected response to %v: %d %q", tc.cause, rec.Code, rec.Body.String())
		}
	}
}
func TestTemporaryAccessExpiresBeforeSweep(t *testing.T) {
	l := setup(t)
	_, key := l.key(t, "a", true)
	_, other := l.key(t, "b", false)
	set := func(stmt string) {
		t.Helper()
		res, err := l.s.db.Exec(stmt, now()-1)
		if err != nil {
			t.Fatal(err)
		}
		if n, err := res.RowsAffected(); err != nil || n != 1 {
			t.Fatalf("fixture: wanted one row, got %d (%v)", n, err)
		}
	}
	preview := l.send(t, "a", "POST", "/api/v1/steam/preview", m{"version": 1, "games": []m{{"appid": 1145360, "name": "Hades"}}}, 200)
	action := m{"op": "add_copy", "gameId": 10012, "system": "sw", "kind": "physical", "requestId": "expiry-check"}
	proposal := l.send(t, key, "POST", "/api/v1/tools/propose_change", action, 200)
	set("UPDATE imports SET expires=? WHERE owner='a'")
	set("UPDATE proposals SET expires=? WHERE owner='a'")
	l.send(t, "a", "POST", "/api/v1/steam/apply", m{"id": preview["id"], "selected": []m{{"appid": 1145360, "target": 10041}}}, 404)
	l.send(t, "a", "POST", "/api/v1/proposals/"+proposal["id"].(string), m{"approve": true}, 404)
	l.send(t, key, "POST", "/api/v1/tools/proposal_status", m{"id": proposal["id"]}, 404)
	if l.send(t, "a", "GET", "/api/v1/library", nil, 200)["version"] != float64(1) {
		t.Fatal("Expired action changed the library")
	}
	set("UPDATE connections SET deadline=? WHERE owner='a'")
	l.send(t, key, "POST", "/api/v1/tools/library_summary", m{}, 401)
	set("UPDATE sessions SET expires=? WHERE owner='a'")
	l.send(t, "a", "GET", "/api/v1/library", nil, 401)
	l.s.Sweep(context.Background())
	for _, tbl := range []string{"sessions", "imports", "proposals", "connections", "proposal_receipts"} {
		var count int
		q := "SELECT count(*) FROM " + tbl
		if tbl != "proposal_receipts" {
			q += " WHERE owner='a'"
		}
		if e := l.s.db.QueryRow(q).Scan(&count); e != nil || count != 0 {
			t.Fatalf("%s after sweep: %d, %v", tbl, count, e)
		}
	}
	l.send(t, other, "POST", "/api/v1/tools/library_summary", m{}, 200)
	l.send(t, "b", "GET", "/api/v1/library", nil, 200)
}
