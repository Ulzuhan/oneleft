package server

import (
	"fmt"
	"strings"
	"testing"
)

func TestPhotoProposalsSwitch2(t *testing.T) {
	l := setup(t)
	_, k := l.key(t, "b", true)
	_, read := l.key(t, "b", false)
	call := func(key, name string, body m) m {
		t.Helper()
		return l.send(t, key, "POST", "/api/v1/tools/"+name, body, 200)
	}
	entries := []struct{ title, ref, edition string }{
		{"Dynasty Warriors: Origins", "Q126199525", ""},
		{"Mario Kart World", "Q131767872", ""},
		{"Pokémon Legends: Z-A (Nintendo Switch 2 Edition)", "Q124672125", "Nintendo Switch 2 Edition"},
	}
	pending := []string{}
	for i, entry := range entries {
		found := call(read, "library_search", m{"set": "discover", "query": entry.title, "system": "Nintendo Switch 2"})
		row := found["entries"].([]any)[0].(map[string]any)
		if row["wikidata"] != entry.ref {
			t.Fatal(row)
		}
		args := m{"system": "sw2", "kind": "physical", "wikidata": entry.ref, "edition": entry.edition}
		pre := call(read, "check_copy", args)
		if pre["duplicate"] != false || (pre["status"] != "new_title" && pre["status"] != "first_copy") {
			t.Fatal(pre)
		}
		args["op"] = "add_copy"
		args["requestId"] = fmt.Sprintf("camera-%d", i)
		p := call(k, "propose_change", args)
		pending = append(pending, p["id"].(string))
		if retry := call(k, "propose_change", args); retry["id"] != p["id"] {
			t.Fatal("duplicate pending")
		}
	}
	if call(k, "library_summary", m{})["copies"] != float64(0) {
		t.Fatal("proposal mutated collection")
	}
	for _, i := range []int{1, 2, 0} {
		l.send(t, "b", "POST", "/api/v1/proposals/"+pending[i], m{"approve": true}, 200)
		entry := entries[i]
		args := m{"system": "NS2", "kind": "physical", "wikidata": entry.ref, "edition": entry.edition}
		check := call(read, "check_copy", args)
		if check["status"] != "duplicate" || check["duplicate"] != true || check["gameId"] == nil {
			t.Fatal("duplicate not detected", check)
		}
		args["op"] = "add_copy"
		l.send(t, k, "POST", proposePath, args, 409)
	}
	if n := call(read, "library_search", m{"system": "sw"})["total"]; n != float64(0) {
		t.Fatal("leaked into Switch", n)
	}
	if n := call(read, "library_search", m{"query": "Leyendas Pokémon Z-A", "system": "switch 2"})["total"]; n != float64(1) {
		t.Fatal("localized owned", n)
	}
	summary := call(read, "library_summary", m{})
	if summary["games"] != float64(3) || summary["copies"] != float64(3) {
		t.Fatal("not 3 copies")
	}
	challenge := call(read, "console_challenge", m{"system": "Nintendo Switch 2", "physical": true})
	if challenge["total"] != float64(19) || challenge["owned"] != float64(1) {
		t.Fatal("false exclusives", challenge)
	}
	args := m{"system": "sw", "kind": "physical", "wikidata": "Q124672125", "edition": "Nintendo Switch 2 Edition"}
	if p := call(read, "check_copy", args); p["status"] != "platform_mismatch" {
		t.Fatal("misplaced edition")
	}
	delete(args, "edition")
	p := call(read, "check_copy", args)
	if p["status"] != "other_copy" {
		t.Fatal("conflated Switch generations")
	}
	args["op"] = "add_copy"
	id := call(k, "propose_change", args)["id"].(string)
	l.send(t, "b", "POST", "/api/v1/proposals/"+id, m{"approve": true}, 200)
	if s := call(k, "library_summary", m{}); s["games"] != float64(3) || s["copies"] != float64(4) {
		t.Fatal("two platforms should share one title")
	}
	if p := call(read, "check_copy", m{"title": "Leyendas Pokémon: Z-A (Edición Nintendo Switch 2)", "system": "sw2", "kind": "physical"}); p["status"] != "review_title" || !strings.Contains(string(encoded(p)), "duplicate") {
		t.Fatal("localized duplicate", p)
	}
}

func TestDuplicateConsentAndEdition(t *testing.T) {
	l := setup(t)
	_, k := l.key(t, "a", true)
	a := m{"op": "add_copy", "system": "Nintendo Switch", "kind": "physical", "gameId": 10001, "edition": "Standard Edition"}
	l.send(t, k, "POST", proposePath, a, 409)
	a["allowDuplicate"] = true
	p := l.send(t, k, "POST", proposePath, a, 200)
	if rows := l.send(t, "a", "GET", "/api/v1/connections", nil, 200)["proposals"].([]any); len(rows) != 0 {
		t.Fatal("old tab cannot confirm a deliberate duplicate")
	}
	decisions := l.send(t, "a", "GET", "/api/v1/connections?review=2", nil, 200)["proposals"].([]any)
	if len(decisions) != 1 || !strings.Contains(string(encoded(decisions)), `"allowDuplicate":true`) {
		t.Fatal("website needs explicit warning")
	}
	l.send(t, "a", "POST", "/api/v1/proposals/"+p["id"].(string), m{"approve": true}, 409)
	l.send(t, "a", "POST", "/api/v1/proposals/"+p["id"].(string), m{"approve": true, "confirmDuplicate": true}, 200)
	if n := l.send(t, k, "POST", "/api/v1/tools/library_summary", m{}, 200)["copies"]; n != float64(2) {
		t.Fatal(n)
	}
	delete(a, "allowDuplicate")
	a["edition"] = "EU"
	l.send(t, k, "POST", proposePath, a, 409) // unspecified original edition
	l.send(t, k, "POST", proposePath, m{"op": "add_copy", "wikidata": "Q131767872", "system": "sw", "kind": "physical"}, 400)
	l.send(t, k, "POST", proposePath, m{"op": "add_copy", "title": "Manual", "system": "Switch 3", "kind": "physical"}, 400)
	l.send(t, k, "POST", proposePath, m{"op": "add_copy", "title": "Manual", "system": "Switch 2", "kind": "physical", "allowDuplicate": true}, 400)
}

func TestManualNameAlias(t *testing.T) {
	l := setup(t)
	_, k := l.key(t, "b", true)
	a := m{"op": "add_copy", "system": "sw2", "kind": "physical", "title": "Leyendas Pokémon: Z-A (Edición Nintendo Switch 2)"}
	id := l.send(t, k, "POST", proposePath, a, 200)["id"].(string)
	l.send(t, "b", "POST", "/api/v1/proposals/"+id, m{"approve": true}, 200)
	b := m{"wikidata": "Q124672125", "system": "sw2", "kind": "physical", "edition": "Nintendo Switch 2 Edition"}
	v := l.send(t, k, "POST", "/api/v1/tools/check_copy", b, 200)
	if v["status"] != "review_title" || v["candidates"].([]any)[0].(map[string]any)["match"] != "duplicate" {
		t.Fatal(v)
	}
	b["op"] = "add_copy"
	l.send(t, k, "POST", proposePath, b, 409)
	query := m{"query": "Pokémon Legends Z-A", "system": "sw2"}
	for _, actor := range []string{"a", "b"} {
		found := l.send(t, actor, "POST", "/api/v1/catalogue", query, 200)
		_, ok := found["entries"].([]any)[0].(map[string]any)["possibleIds"]
		if ok != (actor == "b") {
			t.Fatal("cross-owner lookup", actor)
		}
	}
}
