package library

import "testing"

func TestCompatibleReader(t *testing.T) {
	l := New("Local player")
	if l.Find(10042) == nil || len(Systems) < 95 {
		t.Fatal("missing collection after upgrade")
	}
	game := *l.Find(10041)
	game.Platforms = append(game.Platforms, "sw2")
	if err := l.Apply(Change{Games: []Game{game}}); err == nil {
		t.Fatal("cannot change a verified release by adding another supported console")
	}

	l = New("Local player")
	retro := Game{ID: ManualStart, Name: "Local test game", Genre: "unknown", Platforms: []string{"md"}, State: "pending", Copies: []Copy{unit("retro", "md", "physical")}}
	if err := l.Apply(Change{Games: []Game{retro}}); err != nil {
		t.Fatal("new platform rejected", err)
	}
	l.Catalog()
	for i := range l.Games {
		g := &l.Games[i]
		if g.Exclusive("sw2", false) {
			kind := "digital"
			if g.Physical {
				kind = "physical"
			}
			g.Copies = []Copy{unit("demo", "sw2", kind)}
		}
	}
	l.Visible = []string{"sw2-all"}
	g := *l.Find(10001)
	g.Note = "keep this"
	if err := l.Apply(Change{Games: []Game{g}}); err != nil {
		t.Fatal(err)
	}
	if len(l.Visible) != 1 || !badge(&l, "sw2-all").Earned() || len(l.Find(ManualStart).Copies) != 1 || l.Find(10001).Note != g.Note {
		t.Fatal("lost existing data during recovery")
	}
}
