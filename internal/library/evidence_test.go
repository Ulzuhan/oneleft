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
	if len(l.Goals()) != 24 || badge(&l, "sw2-all").Max != 10 {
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
