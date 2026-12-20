package steam

import (
	"errors"
	"github.com/Ulzuhan/oneleft/internal/library"
	"testing"
)

func minutes(n int) *int { return &n }
func TestImportRepeat(t *testing.T) {
	l := library.New("Noa")
	h := l.Find(10041)
	h.Copies = []library.Copy{{ID: "sw", Sys: "sw", Kind: "physical", Condition: "new", Price: "29.99"}, {ID: "manual", Sys: "pc", Kind: "digital", Condition: "good", Store: "Steam", Edition: "Manual"}}
	h.Note = "personal"
	h.Hrs = 83
	h.Rating = 10
	h.State = "completed"
	p, e := Plan(&l, []Item{{1145360, "Hades", minutes(600)}, {1145360, "Hades", minutes(650)}, {367520, "Hollow Knight", minutes(90)}})
	if e != nil || p.Repeated != 1 || len(p.Rows) != 2 || p.Rows[0].Target != 10041 || p.Rows[1].Source != "Q29300592" {
		t.Fatal(p, e)
	}
	result, e := Apply(&l, p, []Selection{{1145360, 10041}, {367520, 0}})
	if e != nil || result.Added != 1 || result.Matched != 1 {
		t.Fatal(e, result)
	}
	h = l.Find(10041)
	if h.Hrs != 83 || h.Note != "personal" || h.Rating != 10 || h.State != "completed" || len(h.Copies) != 2 || h.Copies[1].Edition != "Manual" || h.Steam.Minutes != 650 {
		t.Fatal("manual data overwritten")
	}
	added := l.FindSource("Q29300592")
	if added == nil || added.Studio != "Team Cherry" || added.Hrs != 1.5 || added.Verified || added.Exclusive("sw", false) {
		t.Fatal("metadata lookup")
	}
	again, e := Plan(&l, []Item{{1145360, "Hades", nil}, {367520, "Hollow Knight", minutes(135)}})
	if e != nil || again.Rows[0].Match != "same" || again.Rows[1].Match != "minutes" {
		t.Fatal(e, again)
	}
	if _, e = Apply(&l, again, []Selection{{367520, added.ID}}); e != nil || added.Steam.Minutes != 135 || added.Hrs != 1.5 {
		t.Fatal(e)
	}
	id, e := l.Reassign(added.ID, added.Steam.CopyID, 0, "Independent edition")
	if e != nil || l.Find(id).Steam.AppID != 367520 || l.Find(added.ID).Steam != nil {
		t.Fatal(e)
	}
	same, _ := Plan(&l, []Item{{367520, "Hollow Knight", nil}})
	if same.Rows[0].Target != id || same.Rows[0].Match != "same" {
		t.Fatal("reimport undid user correction")
	}
}
func TestSteamMatching(t *testing.T) {
	l := library.New("Test")
	for _, set := range [][]Item{nil, {{-1, "Example", nil}}, {{19, "", nil}}, {{2, "Example", minutes(-1)}}, {{329, "A", nil}, {329, "B", nil}}} {
		if _, e := Plan(&l, set); e == nil {
			t.Fatal("accepted invalid import")
		}
	}
	mk := func(name string) library.Game {
		return library.Game{ID: l.Next(), Name: name, Genre: "unknown", State: "pending", Platforms: []string{"sw"}, Copies: []library.Copy{}}
	}
	l.Games = append(l.Games, mk("Arc: Run"))
	l.Games = append(l.Games, mk("Arc Run"))
	p, e := Plan(&l, []Item{{123, "Arc Run", nil}, {620, "Not the title", nil}, {5, "Metroid Dread", nil}})
	if e != nil || p.Rows[0].Match != "choose" || p.Rows[0].Target != 0 || p.Rows[1].Source != "" || p.Rows[2].Match != "new" {
		t.Fatal(e, p)
	}
	if _, e = Apply(&l, p, []Selection{{123, 10012}}); !errors.Is(e, library.ErrInvalid) {
		t.Fatal("unrelated target")
	}
	if _, e = Apply(&l, p, []Selection{{123, p.Rows[0].Choices[1].ID}}); e != nil {
		t.Fatal(e)
	}
}
