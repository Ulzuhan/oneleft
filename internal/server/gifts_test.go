package server

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Ulzuhan/oneleft/internal/library"
)

const giftsAPI = "/api/v1/gifts"
const boardsAPI = "/api/v1/showcases"

func state(t *testing.T, l *lab) giftShelf {
	t.Helper()
	h, e := readShelf(context.Background(), l.s.db, "a")
	if e != nil {
		t.Fatal(e)
	}
	return h
}
func edit(t *testing.T, l *lab, in m, status int) m {
	t.Helper()
	info := l.send(t, "a", "GET", giftsAPI, nil, 200)
	in["revision"] = info["shelf"].(m)["revision"]
	in["version"] = info["version"]
	return l.send(t, "a", "POST", giftsAPI, in, status)
}
func newWish(t *testing.T, l *lab, title, audience string) string {
	t.Helper()
	return edit(t, l, m{"action": "wish", "wish": m{"title": title, "sys": "sw", "kind": "physical", "box": "yes", "boxLanguage": "ES", "allowUsed": true, "budget": 4242, "currency": "EUR", "audience": audience}}, 200)["id"].(string)
}
func listing() m {
	return m{"title": "Hades", "sys": "sw", "kind": "physical", "box": "yes", "boxLanguage": "ES", "currency": "EUR", "price": 2900, "shipping": 400, "fees": 0, "state": "seen", "url": "https://www.facebook.com/marketplace/item/998877/?tracking=secret&seller=secret#secret"}
}
func boardPlan(t *testing.T, l *lab, aud string) m {
	t.Helper()
	info := l.send(t, "a", "GET", giftsAPI, nil, 200)
	p := m{"label": "Noa", "audience": aud, "collection": "all", "allWishes": true, "offers": true}
	if aud == "family" {
		p["expires"] = now() + 604800
	}
	return m{"version": info["version"], "revision": info["shelf"].(m)["revision"], "plan": p}
}
func publish(t *testing.T, l *lab, request m) string {
	t.Helper()
	v := l.send(t, "a", "POST", boardsAPI, request, 200)
	if v["preview"] == nil || v["proof"] == nil {
		t.Fatal("preview required")
	}
	request["proof"] = v["proof"]
	id := l.send(t, "a", "POST", boardsAPI, request, 200)["id"].(string)
	if string(encoded(l.send(t, "", "GET", boardsAPI+"/"+id, nil, 200)["view"])) != string(encoded(v["preview"])) {
		t.Fatal("preview does not match")
	}
	return id
}
func guest(l *lab, id string, input m) (int, m) {
	req := httptest.NewRequest("POST", l.s.cfg.Origin+boardsAPI+"/"+id+"/guest", bytes.NewReader(encoded(input)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", l.s.cfg.Origin)
	w := httptest.NewRecorder()
	l.s.ServeHTTP(w, req)
	var out m
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out
}
func TestGiftsPublicProjection(t *testing.T) {
	l := setup(t)
	id := newWish(t, l, "Hades", "public")
	newWish(t, l, "Private edition", "private")
	newWish(t, l, "Family edition", "family")
	in := listing()
	f := edit(t, l, m{"action": "offer", "target": id, "offer": in}, 200)["id"].(string)
	edit(t, l, m{"action": "connect", "id": f, "target": id, "audience": "public"}, 200)
	p := boardPlan(t, l, "public")
	p["plan"].(m)["alias"] = "noa-2026"
	preview := l.send(t, "a", "POST", boardsAPI, p, 200)
	p["proof"] = "bad"
	l.send(t, "a", "POST", boardsAPI, p, 409)
	delete(p, "proof")
	edit(t, l, m{"action": "offer", "offer": m{"title": "Not shared", "state": "seen", "url": "https://example.org/listing/22", "currency": "EUR"}}, 200)
	p["proof"] = preview["proof"]
	l.send(t, "a", "POST", boardsAPI, p, 409)
	p = boardPlan(t, l, "public")
	p["plan"].(m)["alias"] = "noa-2026"
	board := publish(t, l, p)
	path := boardsAPI + "/" + board
	res := l.send(t, "", "GET", boardsAPI+"/@noa-2026", nil, 200)
	str := string(encoded(res))
	for _, word := range []string{"shop", "secret", "29.95", "do not share", "my review", "Private edition", "Not shared", "Family edition", "4242", "budget", "condition_id", "first", "seller", "tracking", "holds", "gameId", "library", "copies"} {
		if strings.Contains(str, word) {
			t.Fatalf("private field %q", word)
		}
	}
	if !strings.Contains(str, "Hades") || !strings.Contains(str, "998877") || !strings.Contains(str, "2900") {
		t.Fatal(str)
	}
	if v := l.send(t, "", "GET", path+"?known="+res["revision"].(string), nil, 200); len(v) != 1 {
		t.Fatal("poll returned full view")
	}
	if v := l.send(t, "", "GET", "/api/v1/directory", nil, 200)["raw"].(string); !strings.Contains(v, "showcase") || !strings.Contains(v, board) {
		t.Fatal(v)
	}
	if code, _ := guest(l, board, m{"action": "status"}); code != 404 {
		t.Fatal("reservations on public")
	}
	if code, _ := guest(l, board, m{"action": "report", "offer": f}); code != 200 {
		t.Fatal("report")
	}
	if v := l.send(t, "a", "GET", giftsAPI, nil, 200); v["reports"].(m)[f] == nil {
		t.Fatal("report unavailable")
	}
	if !strings.Contains(string(encoded(l.send(t, "", "GET", path, nil, 200))), "998877") {
		t.Fatal("report unilaterally unlisted")
	}
	edit(t, l, m{"action": "review", "id": f, "state": "sold"}, 200)
	str = string(encoded(l.send(t, "", "GET", path, nil, 200)))
	if strings.Contains(str, "998877") || !strings.Contains(str, "Hades") {
		t.Fatal("sold item")
	}
	edit(t, l, m{"action": "review", "id": f, "state": "seen"}, 200)
	if strings.Contains(string(encoded(l.send(t, "", "GET", path, nil, 200))), "998877") {
		t.Fatal("automatically republished")
	}
	edit(t, l, m{"action": "removeWish", "id": id}, 200)
	if strings.Contains(string(encoded(l.send(t, "", "GET", path, nil, 200))), "Hades") {
		t.Fatal("retained removed wish")
	}
	l.send(t, "b", "DELETE", path, nil, 404)
	l.send(t, "a", "DELETE", path, nil, 200)
	l.send(t, "", "GET", path, nil, 404)
	l.send(t, "", "GET", boardsAPI+"/@noa-2026", nil, 404)
	p = boardPlan(t, l, "public")
	p["plan"].(m)["alias"] = "noa-2026"
	l.send(t, "a", "POST", boardsAPI, p, 409)
}
func TestReservationsRaceAndPrivacy(t *testing.T) {
	l := setup(t)
	w := newWish(t, l, "Hades", "family")
	f := edit(t, l, m{"action": "offer", "target": w, "offer": listing()}, 200)["id"].(string)
	edit(t, l, m{"action": "connect", "id": f, "target": w, "audience": "public"}, 400)
	edit(t, l, m{"action": "connect", "id": f, "target": w, "audience": "family"}, 200)
	boards := []string{publish(t, l, boardPlan(t, l, "family")), publish(t, l, boardPlan(t, l, "family"))}
	path := boardsAPI + "/" + boards[0] + "/guest"
	if l.send(t, "a", "POST", path, m{"action": "status"}, 200)["owner"] != true {
		t.Fatal("owner view")
	}
	l.send(t, "", "POST", path, m{"action": "status"}, 403)
	if v := l.send(t, "", "GET", "/api/v1/directory", nil, 200)["raw"]; v != "[]" {
		t.Fatal("family in directory")
	}
	in := []m{}
	for range 2 {
		in = append(in, m{"action": "hold", "secret": randID(), "browser": randID(), "wish": w})
	}
	type response struct{ k, code int }
	start := make(chan struct{})
	done := make(chan response, 2)
	for i := range 2 {
		go func() { <-start; c, _ := guest(l, boards[i], in[i]); done <- response{i, c} }()
	}
	close(start)
	first, second := <-done, <-done
	if first.code != 200 {
		first, second = second, first
	}
	if first.code != 200 || second.code != 409 {
		t.Fatalf("race %v %v", first, second)
	}
	mine, theirs := in[first.k], in[second.k]
	won, lost := boards[first.k], boards[second.k]
	if c, v := guest(l, won, mine); c != 200 || v["holds"].([]any)[0].(m)["mine"] != true {
		t.Fatal("lost response")
	}
	if c, v := guest(l, lost, m{"action": "status"}); c != 200 || len(v["holds"].([]any)[0].(m)) != 1 {
		t.Fatal("guest learned details")
	}
	if v := l.send(t, "a", "GET", giftsAPI, nil, 200); strings.Contains(string(encoded(v)), "purchased") {
		t.Fatal("spoiler")
	}
	theirs["action"] = "release"
	if c, _ := guest(l, lost, theirs); c != 409 {
		t.Fatal("release another's gift")
	}
	mine["action"] = "buy"
	if c, v := guest(l, won, mine); c != 200 || v["holds"].([]any)[0].(m)["purchased"] != true {
		t.Fatal(c, v)
	}
	edit(t, l, m{"action": "review", "id": f, "state": "sold"}, 200)
	if _, v := guest(l, lost, m{"action": "status"}); len(v["holds"].([]any)) != 1 {
		t.Fatal("lost reservation with listing")
	}
	mine["action"] = "release"
	for range 2 {
		if c, _ := guest(l, won, mine); c != 200 {
			t.Fatal("release retry")
		}
	}
	theirs["action"] = "hold"
	if c, _ := guest(l, lost, theirs); c != 200 {
		t.Fatal("freed slot unavailable")
	}
	if _, e := l.s.db.Exec("UPDATE gift_holds SET expires=?", now()-1); e != nil {
		t.Fatal(e)
	}
	mine["action"] = "hold"
	if c, _ := guest(l, won, mine); c != 200 {
		t.Fatal("expiry")
	}
	l.send(t, "a", "DELETE", boardsAPI+"/"+won, nil, 200)
	if _, v := guest(l, lost, m{"action": "status"}); len(v["holds"].([]any)) != 0 {
		t.Fatal("orphaned reservation")
	}
	if _, e := l.s.db.Exec("UPDATE showcases SET expires=1"); e != nil {
		t.Fatal(e)
	}
	if c, _ := guest(l, lost, theirs); c != 404 {
		t.Fatal("expired family")
	}
	l.s.Sweep(context.Background())
}
func TestSteamAndBarcodeRequireSeparateConsent(t *testing.T) {
	l := setup(t)
	rec := shelf(t, l, "a")
	g := rec.Find(10041)
	g.Copies = []library.Copy{
		{ID: "steam-a", Kind: "digital", Sys: "pc", Store: "Steam", Price: "40.50"},
		{ID: "steam-b", Kind: "digital", Sys: "pc", Store: "Steam", Price: "20.00"},
		{ID: "other", Kind: "digital", Sys: "pc", Store: "Other Shop"},
		{ID: "cart", Kind: "physical", Sys: "sw", Details: library.Details{Barcode: "0123456789012"}},
	}
	l.send(t, "a", "POST", "/api/v1/changes", m{"version": rec.Version, "games": []*library.Game{g}}, 200)
	p := boardPlan(t, l, "public")
	plan := p["plan"].(m)
	plan["collection"] = "selected"
	plan["games"] = []int{g.ID}
	peek := func() []any {
		x := l.send(t, "a", "POST", boardsAPI, p, 200)["preview"].(m)["owned"].([]any)
		for _, field := range []string{"Other Shop", "40.50", "20.00", "steam-a", "steam-b", "Store", "store"} {
			if strings.Contains(string(encoded(x)), field) {
				t.Fatalf("private storefront %q", field)
			}
		}
		return x
	}
	rows := peek()
	if len(rows) != 2 || strings.Contains(string(encoded(rows)), "steam") || strings.Contains(string(encoded(rows)), "0123456789012") {
		t.Fatal("disclosed hidden details or multiplicity")
	}
	plan["steam"] = true
	rows = peek()
	if len(rows) != 3 || rows[0].(m)["steam"] != true || strings.Contains(string(encoded(rows)), "0123456789012") {
		t.Fatal("Steam flag revealed too much")
	}
	plan["codes"] = true
	if !strings.Contains(string(encoded(peek())), "0123456789012") {
		t.Fatal("opt-in barcode absent")
	}
}

func TestGiftIsolationAndRemoval(t *testing.T) {
	l := setup(t)
	w := newWish(t, l, "Hades", "family")
	edit(t, l, m{"action": "wish", "wish": m{"title": "HADES", "sys": "sw", "kind": "physical", "box": "yes", "boxLanguage": "ES", "audience": "public"}}, 409)
	if len(state(t, l).Wishes) != 1 {
		t.Fatal("duplicate wish")
	}
	second := edit(t, l, m{"action": "wish", "wish": m{"title": "Hades", "sys": "pc", "kind": "digital", "audience": "public"}}, 200)["id"].(string)
	if second == w {
		t.Fatal("distinct formats merged")
	}
	p := boardPlan(t, l, "family")
	board := publish(t, l, p)
	other := boardPlan(t, l, "public")
	other["plan"].(m)["alias"] = "qa-shop"
	publish(t, l, other)
	f := edit(t, l, m{"action": "offer", "offer": listing(), "target": w}, 200)["id"].(string)
	edit(t, l, m{"action": "connect", "target": w, "id": f, "audience": "family"}, 200)
	p = boardPlan(t, l, "family")
	p["plan"].(m)["id"] = board
	q := l.send(t, "a", "GET", giftsAPI, nil, 200)
	for _, row := range q["boards"].([]any) {
		if row.(m)["id"] == board {
			p["plan"].(m)["expires"] = row.(m)["expires"]
		}
	}
	publish(t, l, p)
	if c, _ := guest(l, board, m{"action": "report", "offer": f}); c != 200 {
		t.Fatal(c)
	}
	if c, _ := guest(l, board, m{"action": "hold", "wish": w, "browser": randID(), "secret": randID()}); c != 200 {
		t.Fatal(c)
	}
	id, key := l.key(t, "a", true)
	l.send(t, "a", "POST", "/api/v1/connections/"+id+"/findings", m{"allow": true}, 200)
	l.send(t, key, "POST", "/api/v1/tools/propose_gifts", m{"requestId": "private-2", "wishIds": []string{w}}, 200)
	l.send(t, "b", "POST", giftsAPI, m{"revision": 0, "version": 1, "action": "wish", "wish": m{"title": "Another title", "audience": "private"}}, 200)
	if _, err := l.s.db.Exec("DELETE FROM owners WHERE owner=?", "a"); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"gift_holds", "gift_reports", "showcases", "showcase_previews", "finding_grants", "gift_receipts"} {
		var n int
		if e := l.s.db.QueryRow("SELECT count(*) FROM " + table).Scan(&n); e != nil || n != 0 {
			t.Fatalf("%s cleanup", table)
		}
	}
	if h, err := readShelf(t.Context(), l.s.db, "b"); err != nil || len(h.Wishes) != 1 || h.Wishes[0].Title != "Another title" {
		t.Fatal("cross-owner change")
	}
	if h, err := readShelf(t.Context(), l.s.db, "a"); err != nil || len(h.Wishes) > 0 {
		t.Fatal("data retained after removal")
	}
	l.send(t, "", "GET", boardsAPI+"/@qa-shop", nil, 404)
}

func TestStandardMCPPermissionDiscovery(t *testing.T) {
	l := setup(t)
	req := httptest.NewRequest("POST", l.s.cfg.Origin+"/mcp", nil)
	w := httptest.NewRecorder()
	l.s.ServeHTTP(w, req)
	h := w.Header().Get("WWW-Authenticate")
	if w.Code != 401 || !strings.Contains(h, l.s.cfg.Origin+"/.well-known/oauth-protected-resource/mcp") || strings.Contains(h, "scope=") {
		t.Fatal("challenge hides discovery of proposals")
	}
	v := l.send(t, "", "GET", "/.well-known/oauth-protected-resource/mcp", nil, 200)
	if string(encoded(v["scopes_supported"])) != `["library.read","library.write"]` {
		t.Fatal("missing selectable permissions")
	}
}
func TestPublicationRetryAndRevocation(t *testing.T) {
	for _, audience := range []string{"family", "public"} {
		t.Run(audience, func(t *testing.T) {
			l := setup(t)
			newWish(t, l, "Hades", audience)
			p := boardPlan(t, l, audience)
			if audience == "public" {
				p["plan"].(m)["alias"] = "noa-test"
			}
			id := publish(t, l, p)
			if retry := l.send(t, "a", "POST", boardsAPI, p, 200); retry["id"] != id {
				t.Fatal("second publication")
			}
			p["plan"].(m)["label"] = "Unexpected change"
			l.send(t, "a", "POST", boardsAPI, p, 409)
			p["plan"].(m)["label"] = "Noa"
			l.send(t, "b", "POST", boardsAPI, p, 409)
			if rows := l.send(t, "a", "GET", giftsAPI, nil, 200)["boards"].([]any); len(rows) != 1 {
				t.Fatal(len(rows))
			}
			l.send(t, "a", "DELETE", boardsAPI+"/"+id, nil, 200)
			l.send(t, "a", "POST", boardsAPI, p, 409)
			l.send(t, "", "GET", boardsAPI+"/"+id, nil, 404)
			p = boardPlan(t, l, audience)
			p["proof"] = l.send(t, "a", "POST", boardsAPI, p, 200)["proof"]
			if _, err := l.s.db.Exec("UPDATE showcase_previews SET expires=?", now()-1); err != nil {
				t.Fatal(err)
			}
			l.s.Sweep(context.Background())
			l.send(t, "a", "POST", boardsAPI, p, 409)
		})
	}
}
func TestAcquiredLegacyWishCanStillWithdrawFromOriginalShares(t *testing.T) {
	for _, action := range []string{"wish", "removeWish"} {
		t.Run(action, func(t *testing.T) {
			l := setup(t)
			const a, b = 10002, 10012
			l.send(t, "a", "POST", "/api/v1/changes", m{"version": 1, "wish": []int{a, b}}, 200)
			v := shelf(t, l, "a").Version
			var paths []string
			for _, aud := range []string{"link", "public", "invite"} {
				p := m{"version": v, "scope": "wish", "audience": aud}
				if aud == "invite" {
					p["invite"] = handle("b")
				}
				id := l.send(t, "a", "POST", "/api/v1/shares", p, 201)["id"].(string)
				paths = append(paths, "/api/v1/shares/"+id)
			}
			if err := l.s.transaction(context.Background(), func(tx *sql.Tx) error {
				rec, err := load(context.Background(), tx, "a")
				if err != nil {
					return err
				}
				rec.Find(a).Copies = []library.Copy{{ID: "one", Sys: "sw", Kind: "digital"}}
				rec.Wish = []int{b}
				return rec.persist(tx, "a")
			}); err != nil {
				t.Fatal(err)
			}
			var old wish
			for _, w := range state(t, l).Wishes {
				if w.Legacy == a {
					old = w
				}
			}
			if old.ID == "" || old.Audience != "private" {
				t.Fatal("acquisition lost original wish")
			}
			for _, p := range paths {
				if s := string(encoded(l.send(t, "b", "GET", p, nil, 200))); !strings.Contains(s, "ARMS") || !strings.Contains(s, "Metroid") {
					t.Fatal("edited a published snapshot on acquisition")
				}
			}
			old.Kind = "physical"
			edit(t, l, m{"id": old.ID, "action": action, "wish": old}, 200)
			for _, p := range paths {
				if s := string(encoded(l.send(t, "b", "GET", p, nil, 200))); strings.Contains(s, "ARMS") || !strings.Contains(s, "Metroid") {
					t.Fatal("legacy link did not respect explicit withdrawal")
				}
			}
			saved := shelf(t, l, "a")
			if !saved.Library.Find(a).Has("sw", false) {
				t.Fatal("changed inventory")
			}
		})
	}
}
