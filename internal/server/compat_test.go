package server

import "testing"

func TestOlderReviewerRequiresKnownFields(t *testing.T) {
	if !reviewable([]byte(`{"op":"add_copy","system":"sw","gameId":10001,"kind":"physical"}`), &action{}) {
		t.Fatal("invalidated an existing request")
	}
	if !reviewable([]byte(`{"op":"add_copy","kind":"physical","system":"sw2","gameId":10042,"allowDuplicate":true}`), &action{}) {
		t.Fatal("current reader must recognise duplicate consent and new hardware")
	}
	for _, raw := range []string{`{"op":"add_copy","system":"sw","futureConsent":true}`, `{"op":"add_copy","system":"future-console"}`, "null", "{}", "{"} {
		if reviewable([]byte(raw), &action{}) {
			t.Fatal("cannot decide an incomplete request or ignore new consent fields")
		}
	}
}

func TestOpenTabDuringCatalogueUpgrade(t *testing.T) {
	l := setup(t)
	_, key := l.key(t, "b", true)
	add := func(title, system string) string {
		t.Helper()
		return l.send(t, key, "POST", proposePath, m{"op": "add_copy", "kind": "physical", "system": system, "title": title}, 200)["id"].(string)
	}
	original, current, retro := add("Original game", "sw"), add("New game", "sw2"), add("Retro game", "md")
	rows := func(query string) []any {
		t.Helper()
		return l.send(t, "b", "GET", "/api/v1/connections"+query, nil, 200)["proposals"].([]any)
	}
	for _, query := range []string{"", "?review=1"} {
		old := rows(query)
		if len(old) != 1 || old[0].(map[string]any)["id"] != original {
			t.Fatal("an open tab must only see proposals it can render")
		}
	}
	if len(rows("?review=2")) != 3 {
		t.Fatal("missing reviews after a reload")
	}
	l.send(t, "b", "POST", "/api/v1/proposals/"+original, m{"approve": true}, 200)
	if len(rows("")) != 0 || len(rows("?review=2")) != 2 {
		t.Fatal("mixed tabs lost a pending review")
	}
	for _, id := range []string{current, retro} {
		if l.send(t, key, "POST", "/api/v1/tools/proposal_status", m{"id": id}, 200)["status"] != "pending" {
			t.Fatal("fallback changed an independent proposal")
		}
		l.send(t, "b", "POST", "/api/v1/proposals/"+id, m{"approve": true}, 200)
	}
	if len(rows("?review=2")) != 0 {
		t.Fatal("review remained after approval")
	}
}
