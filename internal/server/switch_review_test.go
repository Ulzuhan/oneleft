package server

import (
	"encoding/json"
	"github.com/Ulzuhan/oneleft/internal/library"
	"slices"
	"testing"
)

func TestSwitchSelectionUpgradeAndArchive(t *testing.T) {
	old := library.New("Collector")
	old.Games = slices.DeleteFunc(old.Games, func(g library.Game) bool { return g.ID > 10171 })
	for i := range old.Games {
		g := &old.Games[i]
		if g.Exclusive("sw", false) || g.Exclusive("sw2", false) {
			kind := "digital"
			if g.Physical {
				kind = "physical"
			}
			g.Copies = []library.Copy{{ID: "owned", Kind: kind, Sys: g.Platforms[0]}}
		}
	}
	current := record{Library: old, Version: 4}
	if e := current.restoreDetails(encoded(extras{Selection: "2026.12-5", Focus: "sw"})); e != nil {
		t.Fatal(e)
	}
	current.Catalog()
	if current.Focus != "sw" || len(current.Milestones) != 4 {
		t.Fatal("missing upgrade", current.Milestones)
	}
	legacy, extension := current.compatible()
	restored := record{}
	if e := json.Unmarshal(legacy, &restored.Library); e != nil {
		t.Fatal(e)
	}
	if e := restored.restoreDetails(extension); e != nil {
		t.Fatal(e)
	}
	if e := validArchive(&restored.Library); e != nil {
		t.Fatal("could not round-trip previous goals", e)
	}
	if m := restored.Milestones["sw-all"]; m.Selection != "2026.12-5" || m.At != 0 || m.Target != 105 || !m.Previous {
		t.Fatal("old badge replaced", m)
	}
	for _, v := range []library.Milestone{{Selection: "2026.12-5", Target: 269, Previous: true}, {Selection: "2026.12-5", Target: 105}, {Selection: "2026.12-99", Target: 105, Previous: true}} {
		restored.Milestones["sw-all"] = v
		if validArchive(&restored.Library) == nil {
			t.Fatal("invalid undated milestone", v)
		}
	}
}

func TestSwitchEvidenceAndBoxedDownload(t *testing.T) {
	l := setup(t)
	_, key := l.key(t, "b", true)
	for _, set := range []struct {
		system               string
		total, cart, matches int
	}{{"sw", 269, 148, 310}, {"sw2", 27, 19, 31}} {
		data := l.tool(t, key, "exclusive_catalog", m{"system": set.system})
		if data["reviewedOverlap"] != float64(set.matches) || data["pending"] != float64(0) || data["completeCatalogue"] != false || data["reviewed"] != float64(set.total) {
			t.Fatalf("review coverage %v", data)
		}
		for _, format := range []bool{false, true} {
			ids := map[float64]bool{}
			max := set.total
			if format {
				max = set.cart
			}
			for start := 0; start < max; start += 20 {
				page := l.tool(t, key, "console_challenge", m{"system": set.system, "physical": format, "offset": start, "limit": 20})
				rows := page["missing"].([]any)
				if page["total"] != float64(max) || page["owned"] != float64(0) || len(rows) != min(20, max-start) || page["hasMore"] != (start+20 < max) || page["completeCatalogue"] != false {
					t.Fatal("incomplete challenge page", set.system, format, start)
				}
				for _, row := range rows {
					v := row.(m)
					id := v["id"].(float64)
					if ids[id] || format && v["evidence"].(m)["format"] == "download" {
						t.Fatal("duplicate or wrong edition", id)
					}
					ids[id] = true
				}
			}
			if len(ids) != max {
				t.Fatal("missing games", len(ids))
			}
		}
	}
	label := m{"kind": "physical", "system": "sw", "wikidata": "Q110247698"}
	mismatch := l.tool(t, key, "check_copy", label)
	if mismatch["status"] != "format_mismatch" || mismatch["boxMedium"] != "code" {
		t.Fatal(mismatch)
	}
	label["medium"] = "code"
	ok := l.tool(t, key, "check_copy", label)
	if ok["status"] != "first_copy" {
		t.Fatal(ok)
	}
	info := l.tool(t, key, "library_get", m{"id": ok["gameId"]})["selectionEvidence"].(m)
	if info["boxedCode"] != true || info["format"] != "download" || info["secondary"] == nil {
		t.Fatal(info)
	}
	label["op"] = "add_copy"
	pending := l.tool(t, key, "propose_change", label)
	review := l.send(t, "b", "GET", currentFeed, nil, 200)["proposals"].([]any)[0].(m)
	l.send(t, "b", "POST", "/api/v1/proposals/"+pending["id"].(string), m{"approve": true, "proof": review["proof"]}, 200)
	rec := shelf(t, l, "b")
	if rec.FindSource("Q110247698").Copies[0].Medium != "code" {
		t.Fatal("lost medium")
	}
	for _, format := range []bool{false, true} {
		page := l.tool(t, key, "console_challenge", m{"system": "sw", "physical": format, "limit": 1})
		want := float64(1)
		if format {
			want = 0
		}
		if page["owned"] != want {
			t.Fatal("boxed code counted as a game card")
		}
	}
}
