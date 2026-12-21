package library

import (
	"slices"
	"strings"
	"testing"
	"time"

	idx "github.com/Ulzuhan/oneleft/internal/catalog"
)

func TestEvidenceAndNewSelections(t *testing.T) {
	l := New("Player")
	for _, g := range l.Games {
		ref, ok := g.Reference()
		if !ok || ref.ID != g.ID || strings.Join(g.Platforms, "|") != ref.Native || (ref.Format == "download") == g.Physical || !strings.HasPrefix(ref.Source, "https://") {
			t.Fatal("bad reference", g.ID)
		}
		if _, e := time.Parse(time.DateOnly, ref.Reviewed); e != nil {
			t.Fatal("bad date")
		}
	}
	if len(l.Goals()) != 24 || badge(&l, "sw2-all").Max != 27 {
		t.Fatal("incomplete goals")
	}
	g := l.Find(10049)
	g.Copies = []Copy{unit("game-key", "sw2", "physical")}
	g.Copies[0].Medium = "keyCard"
	if badge(&l, "sw2-disc").N != 1 {
		t.Fatal("key card not counted")
	}
	g.Copies[0].Medium = "code"
	if badge(&l, "sw2-disc").N != 0 || badge(&l, "sw2-all").N != 1 {
		t.Fatal("boxed code counted as physical")
	}
	g.Copies = []Copy{unit("pass", "sw2", "digital")}
	g.Copies[0].Access = "subscription"
	if !g.Has("sw2", false) || badge(&l, "sw2-all").N != 0 {
		t.Fatal("rental counted as purchase")
	}
}
func TestExpandedSelectionRetainsIdentity(t *testing.T) {
	l := New("player")
	l.Games = slices.DeleteFunc(l.Games, func(g Game) bool { return g.ID > 10044 })
	entry, _ := idx.ByRef("Q136231470")
	game := FromSource(entry, ManualStart)
	game.Name = "My label"
	game.Note = "Keep me"
	game.Hrs = 21
	game.Platforms = []string{"sw", "sw2"}
	game.Copies = []Copy{unit("one", "sw", "physical"), unit("two", "sw2", "physical")}
	l.Games = append(l.Games, game)
	l.Pins = []int{game.ID}
	l.Lists = []List{{ID: "existing", Label: "Original", Games: []int{game.ID}}}
	for _, id := range []int{10042, 10043, 10044} {
		l.Find(id).Copies = []Copy{unit("local", "sw2", "physical")}
	}
	l.PreviousGoals()
	for range 3 {
		l.Catalog()
	}
	if e := l.Validate(); e != nil {
		t.Fatal(e)
	}
	if len(l.Games) != len(catalog) || l.Find(10049) != nil {
		t.Fatal("duplicate record")
	}
	original := l.FindSource(game.Source)
	if original == nil || original.ID != game.ID || original.Note != game.Note || original.Name != game.Name || original.Hrs != game.Hrs || !slices.Equal(original.Copies, game.Copies) || l.Lists[0].Games[0] != game.ID || l.Pins[0] != game.ID {
		t.Fatal("lost owner fields")
	}
	if !original.Exclusive("sw2", true) || original.Exclusive("sw", true) || badge(&l, "sw2-all").N != 4 || badge(&l, "sw2-disc").N != 4 {
		t.Fatal("incorrect selection")
	}
	if !l.Milestones["sw2-all"].Previous || l.Milestones["sw2-all"].Target != 3 || l.Milestones["sw2-all"].At != 0 || badge(&l, "sw2-all").Earned() {
		t.Fatal("past and current achievement confused")
	}
}
func TestSwitchPokemonCatalogueUpgrade(t *testing.T) {
	l := New("Noa")
	l.Games = slices.DeleteFunc(l.Games, func(g Game) bool { return g.ID > 10073 })
	for i := range l.Games {
		g := &l.Games[i]
		if !g.Exclusive("sw", false) {
			continue
		}
		kind := "physical"
		if !g.Physical {
			kind = "digital"
		}
		g.Copies = []Copy{unit("old", "sw", kind)}
	}
	entry, _ := idx.ByRef("Q61951031")
	sword := FromSource(entry, ManualStart)
	sword.Name = "Mi Pokémon Espada"
	sword.Note = "Conservar"
	sword.Copies = []Copy{unit("own", "sw", "physical")}
	l.Games = append(l.Games, sword)
	l.Lists = []List{{ID: "collection", Label: "Games", Games: []int{sword.ID}}}
	l.Pins = []int{sword.ID}
	l.Milestones = map[string]Milestone{"sw-disc": {Selection: "2026.12-3", At: 1777777777, Target: 21}}
	l.PreserveSwitchGoals()
	l.Catalog()
	l.Catalog()
	if err := l.Validate(); err != nil {
		t.Fatal(err)
	}
	if got := l.Milestones["sw-all"]; got.Target != 22 || !got.Previous || got.Selection != "2026.12-3" || got.At != 0 || l.Milestones["sw-disc"].At != 1777777777 {
		t.Fatal(l.Milestones)
	}
	if l.Find(10076) != nil || l.FindSource(sword.Source).ID != sword.ID || l.Pins[0] != sword.ID || l.Lists[0].Games[0] != sword.ID ||
		l.Find(sword.ID).Note != "Conservar" || l.Find(sword.ID).Name != sword.Name || !slices.Equal(l.Find(sword.ID).Copies, sword.Copies) {
		t.Fatal("renumbered or lost personal data")
	}
	for _, v := range []struct{ ref, term string }{
		{"Q54497780", "let s go pikachu"}, {"Q54498208", "let s go evoli"}, {"Q61951031", "pokemon schwert"}, {"Q61951086", "pokemon escudo"},
		{"Q81650917", "equipo de rescate dx"}, {"Q105690885", "diamante brillante"}, {"Q105690902", "perla reluciente"}, {"Q105688771", "leyendas pokemon arceus"},
		{"Q111031670", "pokemon escarlata"}, {"Q111031687", "pokemon purpura"}, {"Q119833218", "detective pikachu el regreso"}, {"Q123378185", "pokken tournament dx"},
	} {
		g := l.FindSource(v.ref)
		if g == nil || !g.MatchesTitle(v.term) || !g.Exclusive("sw", true) || g.Exclusive("sw2", false) {
			t.Fatal(v.ref, v.term)
		}
		ref, ok := g.Reference()
		if !ok || !strings.HasPrefix(ref.Source, "https://www.nintendo.com/") || ref.Reviewed != "2026-12-21" {
			t.Fatal(v.ref)
		}
	}
	for _, ref := range []string{"Q124672125", "Q96622951", "Q135442515", "Q54463463", "Q132798308", "Q96406047", "Q93807404", "Q28312052", "Q110875814", "Q113956704"} {
		g := Game{ID: ManualStart + 1, Source: ref, Platforms: []string{"sw"}}
		proof, ok := g.Reference()
		if !ok || proof.ID != 0 || proof.Source == "" || g.Exclusive("sw", false) {
			t.Fatal("wrong exclusive", ref)
		}
	}
	if b := badge(&l, "sw-all"); b.N != 23 || b.Max != 269 || b.Earned() {
		t.Fatal(b)
	}
	if b := badge(&l, "sw-disc"); b.N != 22 || b.Max != 148 || b.Earned() {
		t.Fatal(b)
	}
}
func TestPriorTargetsSurviveLargerSelection(t *testing.T) {
	l := New("Player")
	l.Games = slices.DeleteFunc(l.Games, func(g Game) bool { return g.ID > 10114 })
	for i := range l.Games {
		g := &l.Games[i]
		if !g.Exclusive("sw", false) && !g.Exclusive("sw2", false) {
			continue
		}
		kind := "physical"
		if !g.Physical {
			kind = "digital"
		}
		g.Copies = []Copy{unit("mine", g.Platforms[0], kind)}
	}
	entry, _ := idx.ByRef("Q136231263")
	player := FromSource(entry, ManualStart)
	player.Name = "Mi edición de Fire Emblem"
	player.Note = "Stay here"
	player.Copies = []Copy{unit("new", "sw2", "physical")}
	l.Games = append(l.Games, player)
	l.Pins = []int{player.ID}
	l.Milestones = map[string]Milestone{"sw-disc": {At: 1777777777, Selection: "2026.12-3", Target: 21}}
	for range 2 {
		l.PreserveV2Goals()
		l.Catalog()
	}
	if err := l.Validate(); err != nil {
		t.Fatal(err)
	}
	for key, target := range map[string]int{"sw-all": 63, "sw2-all": 10, "sw2-disc": 8} {
		if got := l.Milestones[key]; got.Target != target || !got.Previous || got.Selection != "2026.12-4" || got.At != 0 || badge(&l, key).Earned() {
			t.Fatal(key, got)
		}
	}
	if l.Milestones["sw-disc"].At != 1777777777 || l.Find(10115) != nil || l.FindSource(player.Source).ID != player.ID || l.Find(player.ID).Name != player.Name || l.Find(player.ID).Note != player.Note || badge(&l, "sw2-all").N != 11 || l.Pins[0] != player.ID {
		t.Fatal("owner fields, totals or milestone lost")
	}
	l.Milestones = nil
	l.Games = slices.DeleteFunc(l.Games, func(g Game) bool { return g.ID == 10042 })
	l.PreserveV2Goals()
	if _, ok := l.Milestones["sw2-all"]; ok {
		t.Fatal("incomplete set earned an award")
	}
}

func TestReviewDoesNotConfirmCandidates(t *testing.T) {
	seen := map[string]bool{}
	for _, sys := range Systems {
		date, coverage, _, total := idx.Review(sys, "", 0, 2)
		if _, e := time.Parse(time.DateOnly, date); e != nil || len(coverage.Queue) != total || total > coverage.Matched || coverage.Matched > min(coverage.Index, coverage.External) {
			t.Fatalf("check %s %s (%d)", sys, date, total)
		}
		for _, ref := range coverage.Queue {
			if _, ok := references[ref]; ok || seen[ref] {
				t.Fatal("duplicate or already reviewed", ref)
			}
			seen[ref] = true
			g, ok := idx.ByRef(ref)
			if !ok || len(g.Platforms) != 1 || g.Platforms[0] != sys {
				t.Fatal("not in the index", ref)
			}
		}
	}
	if len(seen) == 0 {
		t.Fatal("empty review set")
	}
}
