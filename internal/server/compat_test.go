package server

import "testing"

func TestOlderReviewerRequiresKnownFields(t *testing.T) {
	if !reviewable([]byte(`{"op":"add_copy","system":"sw","gameId":10001,"kind":"physical"}`), &action{}) {
		t.Fatal("invalidated an existing request")
	}
	for _, raw := range []string{`{"op":"add_copy","system":"sw","allowDuplicate":true}`, `{"op":"add_copy","system":"sw2"}`, "null", "{}", "{"} {
		if reviewable([]byte(raw), &action{}) {
			t.Fatal("cannot decide an incomplete request or ignore new consent fields")
		}
	}
}
