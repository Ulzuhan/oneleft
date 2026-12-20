package server

import (
	"fmt"
	"testing"
)

const proposePath = "/api/v1/tools/propose_change"

func TestIndependentApprovals(t *testing.T) {
	l := setup(t)
	_, key := l.key(t, "b", true)
	_, second := l.key(t, "b", true)
	_, other := l.key(t, "a", true)
	proposals := []m{
		{"gameId": 10001, "system": "sw"},
		{"wikidata": "Q126199525", "system": "ps5"},
		{"title": "Manual test game", "system": "cube"},
		{"gameId": 10012, "system": "sw"},
	}
	ids := make([]string, len(proposals))
	send := func(key string, a m) m { t.Helper(); return l.send(t, key, "POST", proposePath, a, 200) }
	status := func(key, id string) any {
		t.Helper()
		return l.send(t, key, "POST", "/api/v1/tools/proposal_status", m{"id": id}, 200)["status"]
	}
	for i, a := range proposals {
		a["op"] = "add_copy"
		a["kind"] = "physical"
		a["requestId"] = fmt.Sprintf("photo-000%d", i)
		ids[i] = send(key, a)["id"].(string)
	}
	// Two clients for the same shelf tried to add the same physical copy.
	duplicate := send(second, proposals[0])["id"].(string)
	untouched := send(other, proposals[1])["id"].(string)
	for step, i := range []int{1, 0, 3, 2} {
		if status(key, ids[i]) != "pending" || send(key, proposals[i])["id"] != ids[i] {
			t.Fatal("lost pending proposal", i)
		}
		path := "/api/v1/proposals/" + ids[i]
		l.send(t, "b", "POST", path, m{"approve": true}, 200)
		l.send(t, "b", "POST", path, m{"approve": true}, 404)
		l.send(t, "a", "GET", path, nil, 404)
		l.send(t, key, "GET", path, nil, 401)
		if receipt := l.send(t, "b", "GET", path, nil, 200); len(receipt) != 1 || receipt["status"] != "approved" {
			t.Fatal("web receipt")
		}
		if status(key, ids[i]) != "approved" || send(key, proposals[i])["status"] != "approved" {
			t.Fatal("receipt", i)
		}
		ui := l.send(t, "b", "GET", "/api/v1/connections", nil, 200)["proposals"].([]any)
		if len(ui) != len(ids)-step {
			t.Fatal("wrong queue size")
		}
		for _, item := range ui {
			p := item.(map[string]any)
			if p["stale"] != (step >= 1 && p["id"] == duplicate) {
				t.Fatal("wrong conflict in queue", step)
			}
		}
		if status(other, untouched) != "pending" {
			t.Fatal("cross-owner change")
		}
	}
	if status(second, duplicate) != "stale" || send(second, proposals[0])["status"] != "stale" {
		t.Fatal("conflicting request became current")
	}
	l.send(t, "b", "POST", "/api/v1/proposals/"+duplicate, m{"approve": true}, 409)
	l.send(t, "b", "POST", "/api/v1/proposals/"+duplicate, m{"approve": false}, 200)
	if status(second, duplicate) != "rejected" {
		t.Fatal("rejection")
	}
	sum := l.send(t, key, "POST", "/api/v1/tools/library_summary", m{}, 200)
	if sum["games"] != float64(4) || sum["copies"] != float64(4) {
		t.Fatal("unexpected number of copies")
	}
}

func TestConflictingEditsAndSeparateFormats(t *testing.T) {
	l := setup(t)
	_, key := l.key(t, "a", true)
	proposal := func(a m) string {
		t.Helper()
		return "/api/v1/proposals/" + l.send(t, key, "POST", proposePath, a, 200)["id"].(string)
	}
	decide := func(path string, want int) { t.Helper(); l.send(t, "a", "POST", path, m{"approve": true}, want) }
	first := proposal(m{"op": "progress", "gameId": 10001, "hours": 2})
	later := proposal(m{"op": "progress", "gameId": 10001, "hours": 3})
	phys := proposal(m{"op": "add_copy", "gameId": 10012, "system": "sw", "kind": "physical"})
	digital := proposal(m{"op": "add_copy", "gameId": 10012, "system": "sw", "kind": "digital"})
	decide(first, 200)
	decide(phys, 200)
	decide(later, 409)
	decide(digital, 200)
	decide(later, 409)
	if v := l.send(t, key, "POST", "/api/v1/tools/library_summary", m{}, 200); v["games"] != float64(2) || v["copies"] != float64(3) {
		t.Fatal("separate copies")
	}
}
func TestTwoNewVersionsOneTitle(t *testing.T) {
	l := setup(t)
	_, key := l.key(t, "b", true)
	a := m{"op": "add_copy", "system": "sw", "kind": "physical", "wikidata": "Q124672125", "requestId": "original-1"}
	b := m{"op": "add_copy", "system": "sw2", "kind": "physical", "wikidata": "Q124672125", "edition": "Nintendo Switch 2 Edition", "requestId": "enhanced-1"}
	send := func(a m) m { t.Helper(); return l.send(t, key, "POST", proposePath, a, 200) }
	p, q := send(a), send(b)
	l.send(t, "b", "POST", "/api/v1/proposals/"+p["id"].(string), m{"approve": true}, 200)
	if r := send(b); r["id"] != q["id"] || r["status"] != "pending" {
		t.Fatal("lost second edition", r)
	}
	b["requestId"] = "enhanced-2"
	if send(b)["id"] != q["id"] {
		t.Fatal("duplicate changed identity after binding to existing game")
	}
	l.send(t, "b", "POST", "/api/v1/proposals/"+q["id"].(string), m{"approve": true}, 200)
	if v := l.send(t, key, "POST", "/api/v1/tools/library_summary", m{}, 200); v["games"] != float64(1) || v["copies"] != float64(2) {
		t.Fatal("same source on different platforms")
	}
}
func TestUnreadableProposalIsIsolated(t *testing.T) {
	for _, broken := range []string{"null", "{", "{}", `{"op":7}`, `{"op":"add_copy","gameId":10001,"system":"sw","kind":"physical","futureConsent":true}`} {
		t.Run(broken, func(t *testing.T) {
			l := setup(t)
			_, key := l.key(t, "b", true)
			add := func(id int) string {
				return l.send(t, key, "POST", proposePath, m{"op": "add_copy", "gameId": id, "system": "sw", "kind": "physical"}, 200)["id"].(string)
			}
			bad, good := add(10001), add(10002)
			if _, err := l.s.db.Exec("UPDATE proposals SET action=? WHERE id=?", []byte(broken), bad); err != nil {
				t.Fatal(err)
			}
			rows := l.send(t, "b", "GET", "/api/v1/connections", nil, 200)["proposals"].([]any)
			if len(rows) != 2 {
				t.Fatal("other reviews unavailable")
			}
			for _, raw := range rows {
				row := raw.(map[string]any)
				a := row["action"].(map[string]any)
				if row["id"] == bad && (row["stale"] != true || len(a) != 0) || row["id"] == good && (row["stale"] != false || a["op"] != "add_copy") {
					t.Fatal("bad or missing action", row)
				}
			}
			l.send(t, "b", "POST", "/api/v1/proposals/"+good, m{"approve": true}, 200)
			l.send(t, "b", "POST", "/api/v1/proposals/"+bad, m{"approve": true}, 409)
			l.send(t, "b", "POST", "/api/v1/proposals/"+bad, m{"approve": false}, 200)
			if rows := l.send(t, "b", "GET", "/api/v1/connections", nil, 200)["proposals"].([]any); len(rows) != 0 {
				t.Fatal("proposal not settled")
			}
		})
	}
}
