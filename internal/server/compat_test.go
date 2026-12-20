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
