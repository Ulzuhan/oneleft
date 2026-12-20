package server

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Race two tabs on every decision, with independent libraries.
func TestConcurrentApprovalsBothOwners(t *testing.T) {
	l := setup(t)
	type outcome struct {
		id     string
		status int
	}
	var batch []struct{ user, id string }
	owners := []string{"a", "b"}
	for _, name := range owners {
		_, key := l.key(t, name, true)
		for i := 0; i < 30; i++ {
			system := []string{"sw", "sw2", "ps5", "md", "gba"}[i%5]
			row := l.send(t, key, http.MethodPost, proposePath, m{"requestId": fmt.Sprintf("fixture-%s-%03d", name, i), "title": fmt.Sprintf("Local sprint %s %d", name, i), "system": system, "kind": "physical", "op": "add_copy"}, 200)
			batch = append(batch, struct{ user, id string }{name, row["id"].(string)})
		}
	}
	start := make(chan struct{})
	out := make(chan outcome, len(batch)*2)
	for _, v := range batch {
		for j := 0; j < 2; j++ {
			go func(owner, id string) {
				r := httptest.NewRequest("POST", l.s.cfg.Origin+"/api/v1/proposals/"+id, bytes.NewReader(encoded(m{"approve": true})))
				sid := l.cookies[owner]
				r.AddCookie(&http.Cookie{Name: l.s.cookieName("session"), Value: sid})
				r.Header.Set("Content-Type", "application/json")
				r.Header.Set("Origin", l.s.cfg.Origin)
				r.Header.Set("X-Kai-Session", hash("api/"+sid))
				w := httptest.NewRecorder()
				<-start
				l.s.ServeHTTP(w, r)
				out <- outcome{id, w.Code}
			}(v.user, v.id)
		}
	}
	close(start)
	success := map[string]int{}
	replay := map[string]int{}
	for i := 0; i < len(batch)*2; i++ {
		r := <-out
		switch r.status {
		case 200:
			success[r.id]++
		case 404:
			replay[r.id]++
		default:
			t.Errorf("unexpected decision HTTP status %d", r.status)
		}
	}
	for _, v := range batch {
		if success[v.id] != 1 || replay[v.id] != 1 {
			t.Fatal("wrong number of decisions")
		}
		if l.send(t, v.user, "GET", "/api/v1/proposals/"+v.id, nil, 200)["status"] != "approved" {
			t.Fatal("missing receipt")
		}
	}
	for i, owner := range owners {
		if len(l.send(t, owner, "GET", "/api/v1/connections?review=2", nil, 200)["proposals"].([]any)) != 0 {
			t.Fatal("pending")
		}
		_, key := l.key(t, owner, false)
		summary := l.send(t, key, "POST", "/api/v1/tools/library_summary", m{}, 200)
		if summary["copies"] != float64(31-i) || summary["games"] != float64(31-i) {
			t.Fatal("wrong final size")
		}
	}
	t.Log("Both owners, 60 independent requests, 120 simultaneous submissions, exactly 60 decisions, no pending rows or duplicate copies")
}
