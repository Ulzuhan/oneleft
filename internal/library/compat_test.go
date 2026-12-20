package library

import "testing"

func TestCompatibleReader(t *testing.T) {
	l := New("Local player")
	if len(l.Games) != 39 || len(Systems) != 8 || len(nextRoster) != 3 || l.expanded() {
		t.Fatal("premature roster upgrade")
	}
	game := *l.Find(10041)
	game.Platforms = append(game.Platforms, "sw2")
	if err := l.Apply(Change{Games: []Game{game}}); err == nil {
		t.Fatal("premature platform write")
	}

	l = New("Local player")
	retro := Game{ID: ManualStart, Name: "Local test game", Genre: "unknown", Platforms: []string{"md"}, State: "pending", Copies: []Copy{unit("retro", "md", "physical")}}
	if err := l.Apply(Change{Games: []Game{retro}}); err == nil {
		t.Fatal("new platform stored on a legacy collection")
	}
	l = New("Local player")
	l.Games = append(l.Games, nextRoster...)
	l.Games = append(l.Games, retro)
	l.Catalog()
	for _, row := range nextRoster {
		g := l.Find(row.ID)
		g.Copies = []Copy{unit("demo", "sw2", "physical")}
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
