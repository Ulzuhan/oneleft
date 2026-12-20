package server

import (
	"encoding/json"
	"fmt"
	"github.com/Ulzuhan/oneleft/internal/library"
	"testing"
)

const currentFeed = "/api/v1/connections?review=3"

func shelf(t *testing.T, l *lab, owner string) record {
	t.Helper()
	rec, e := load(t.Context(), l.s.db, owner)
	if e != nil {
		t.Fatal(e)
	}
	if e = rec.Validate(); e != nil {
		t.Fatal(e)
	}
	return rec
}
func TestShelfBatches(t *testing.T) {
	l := setup(t)
	_, key := l.key(t, "b", true)
	for i := 1; i <= 30; i++ {
		l.send(t, key, "POST", proposePath, m{"op": "add_copy", "title": fmt.Sprint("Test ", i), "kind": "physical", "system": "sw2", "batch": "Shelf", "position": fmt.Sprint(i), "unsure": i > 24, "requestId": fmt.Sprintf("row-000%d", i)}, 200)
	}
	if len(l.send(t, "b", "GET", "/api/v1/connections?review=2", nil, 200)["proposals"].([]any)) != 0 {
		t.Fatal("old client cannot present new metadata")
	}
	feed := l.send(t, "b", "GET", currentFeed, nil, 200)
	selected := []m{}
	var uncertain m
	for _, obj := range feed["proposals"].([]any) {
		p := obj.(m)
		a := p["action"].(m)
		row := m{"id": p["id"], "proof": p["proof"]}
		if a["unsure"] == true {
			uncertain = row
			continue
		}
		selected = append(selected, row)
	}
	path := "/api/v1/review/batch"
	body := m{"rows": selected}
	l.send(t, key, "POST", path, body, 401)
	l.send(t, "b", "POST", path, m{"rows": []m{selected[0], uncertain}}, 409)
	l.send(t, "b", "POST", path, m{"rows": []m{selected[0], selected[0]}}, 400)
	r := l.send(t, "a", "POST", path, body, 200)
	if r["added"] != float64(0) {
		t.Fatal("wrong owner")
	}
	r = l.send(t, "b", "POST", path, body, 200)
	if r["added"] != float64(24) {
		t.Fatal("incorrect batch", r)
	}
	if l.send(t, "b", "POST", path, body, 200)["added"] != float64(0) {
		t.Fatal("replayed")
	}
	if len(l.send(t, "b", "GET", currentFeed, nil, 200)["proposals"].([]any)) != 6 {
		t.Fatal("lost rows")
	}
	rec := shelf(t, l, "b")
	n := 0
	for _, g := range rec.Games {
		for _, c := range g.Copies {
			n++
			if c.Date != "" || c.Condition != "" || c.Price != "" || c.Added == 0 {
				t.Fatal("invented metadata")
			}
		}
	}
	if n != 24 {
		t.Fatal(n)
	}
	g := *rec.Find(library.ManualStart)
	g.Note = "later edit"
	l.send(t, "b", "POST", "/api/v1/changes", m{"version": rec.Version, "games": []library.Game{g}}, 200)
	path = "/api/v1/history/" + r["undo"].(string) + "/undo"
	in := m{"version": rec.Version + 1, "preview": true}
	l.send(t, "a", "POST", path, in, 404)
	prev := l.send(t, "b", "POST", path, in, 200)
	if len(prev["affected"].([]any)) != 23 || len(prev["skipped"].([]any)) != 1 {
		t.Fatal(prev)
	}
	in["preview"] = false
	l.send(t, "b", "POST", path, in, 200)
	rec = shelf(t, l, "b")
	if rec.Find(g.ID).Note != g.Note || len(rec.Find(g.ID).Copies) != 1 || rec.Find(g.ID+1) != nil {
		t.Fatal("undo overwrote later edit")
	}
}
func TestReconfirmPhotoDraft(t *testing.T) {
	l := setup(t)
	id, key := l.key(t, "b", true)
	out := l.send(t, key, "POST", proposePath, m{"op": "add_copy", "gameId": 10042, "system": "sw2", "kind": "physical", "batch": "A", "position": "1", "priceEUR": "0.00", "purchaseDate": "2023-01-03", "boxLanguage": "ES", "medium": "keyCard", "region": "JP", "condition": "new"}, 200)
	pid := out["id"].(string)
	path := "/api/v1/proposals/" + pid
	l.send(t, "b", "POST", path, m{"approve": true}, 409)
	if _, e := l.s.db.Exec("UPDATE proposals SET expires=? WHERE id=?", now()-1, pid); e != nil {
		t.Fatal(e)
	}
	l.s.Sweep(t.Context())
	draft := l.send(t, "b", "GET", currentFeed, nil, 200)["drafts"].([]any)[0].(m)
	l.send(t, "b", "POST", path, m{"approve": true, "proof": draft["proof"]}, 404)
	l.send(t, "a", "POST", path+"/revise", m{"proof": draft["proof"]}, 404)
	l.send(t, "b", "POST", path+"/revise", m{"proof": draft["proof"], "edition": "Deluxe"}, 200)
	l.send(t, "b", "POST", path, m{"approve": true, "proof": draft["proof"]}, 409)
	feed := l.send(t, "b", "GET", currentFeed, nil, 200)
	item := feed["proposals"].([]any)[0].(m)
	if len(feed["drafts"].([]any)) != 0 {
		t.Fatal("draft and pending")
	}
	l.send(t, "b", "POST", path, m{"approve": true, "proof": item["proof"]}, 200)
	rec := shelf(t, l, "b")
	c := rec.Find(10042).Copies[0]
	if c.Price != "0.00" || c.Date != "2023-01-03" || c.Medium != "keyCard" || c.Language != "ES" || c.Edition != "Deluxe" || c.Region != "JP" || c.Condition != "new" {
		t.Fatal(c)
	}
	l.send(t, key, "POST", proposePath, m{"op": "add_copy", "title": "Revoked", "system": "sw", "kind": "physical", "batch": "A"}, 200)
	l.send(t, "b", "DELETE", "/api/v1/connections/"+id, nil, 204)
	var n int
	if err := l.s.db.QueryRow("SELECT count(*) FROM shelf_drafts").Scan(&n); err != nil || n != 0 {
		t.Fatal("revocation", err)
	}
}
func TestHistoryCorrection(t *testing.T) {
	l := setup(t)
	rec := shelf(t, l, "a")
	g := *rec.Find(10001)
	g.Copies[0].Condition = ""
	g.Copies[0].Price = "0.00"
	g.Copies[0].Region = "Europe"
	l.send(t, "a", "POST", "/api/v1/changes", m{"version": 1, "remember": true, "games": []library.Game{g}}, 200)
	prior := shelf(t, l, "a")
	if prior.Find(10001).Copies[0] != g.Copies[0] {
		t.Fatal("missing fields")
	}
	var b []byte
	if e := l.s.db.QueryRow("SELECT collection FROM owners WHERE owner='a'").Scan(&b); e != nil {
		t.Fatal(e)
	}
	var old library.Library
	if json.Unmarshal(b, &old) != nil || old.Find(10001).Copies[0].Condition != "good" || old.Find(10001).Copies[0].Region != "" {
		t.Fatal("incompatible document")
	}
	info := l.send(t, "a", "GET", "/api/v1/history", nil, 200)["history"].([]any)[0].(m)
	l.send(t, "a", "POST", "/api/v1/history/"+info["id"].(string)+"/undo", m{"version": 2}, 200)
	rec = shelf(t, l, "a")
	if rec.Find(10001).Copies[0].Price != "29.95" || rec.Find(10001).Copies[0].Condition != "good" {
		t.Fatal("failed restore")
	}
}
func TestSingleCopyCorrectionUndo(t *testing.T) {
	l := setup(t)
	rec := shelf(t, l, "a")
	g := *rec.Find(10001)
	initial := g.Copies[0]
	g.Copies[0].Edition = "Local edition"
	g.Copies[0].Region = "EU"
	g.Copies[0].Price = ""
	g.Copies[0].Date = ""
	g.Copies[0].Condition = ""
	l.send(t, "a", "POST", "/api/v1/changes", m{"version": rec.Version, "games": []library.Game{g}}, 200)
	entries := l.send(t, "a", "GET", "/api/v1/history", nil, 200)["history"].([]any)
	if len(entries) != 1 || entries[0].(m)["kind"] != "copy" {
		t.Fatal("no single correction")
	}
	endpoint := "/api/v1/history/" + entries[0].(m)["id"].(string) + "/undo"
	rec = shelf(t, l, "a")
	if rec.Find(10001).Copies[0] != g.Copies[0] {
		t.Fatal("edit not stored")
	}
	l.send(t, "a", "POST", endpoint, m{"version": rec.Version, "preview": true}, 200)
	l.send(t, "a", "POST", endpoint, m{"version": rec.Version}, 200)
	rec = shelf(t, l, "a")
	if rec.Find(10001).Copies[0] != initial {
		t.Fatal("single edit did not restore original copy")
	}
}
