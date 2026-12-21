package library

import (
	"errors"
	idx "github.com/Ulzuhan/oneleft/internal/catalog"
	"slices"
	"testing"
)

func badge(l *Library, key string) Badge {
	for _, b := range l.Badges() {
		if b.Key == key {
			return b
		}
	}
	panic("missing goal")
}
func unit(id, sys, kind string) Copy { return Copy{ID: id, Sys: sys, Kind: kind, Condition: "good"} }
func TestConsoleSelections(t *testing.T) {
	l := New("Example player")
	if e := l.Validate(); e != nil {
		t.Fatal(e)
	}
	verified, total := 0, 0
	for i := range l.Games {
		g := &l.Games[i]
		if _, ok := idx.ByRef(g.Source); !ok {
			t.Fatal(g.Name)
		}
		if g.Exclusive("", false) {
			verified++
		}
	}
	for _, k := range Systems {
		total += badge(&l, k+"-all").Max
	}
	if total != 334 || verified != 334 || badge(&l, "sw2-disc").Max != 19 || badge(&l, "sw-disc").Max != 148 || badge(&l, "sw-all").Max != 269 {
		t.Fatal(l.Badges())
	}
	if badge(&l, "pc-all").Earned() || badge(&l, "xbox-all").Earned() {
		t.Fatal("empty selection awarded")
	}
	main := l.Find(10041)
	main.Copies = []Copy{unit("eu", "sw", "physical")}
	if main.Exclusive("sw", false) {
		t.Fatal("multiplatform title used as exclusive")
	}
	manual := Game{ID: ManualStart, Name: "Unconfirmed", Genre: "unknown", State: "pending", Platforms: []string{"sw"}, Copies: []Copy{unit("physical", "sw", "physical")}}
	if e := l.Apply(Change{Games: []Game{manual}}); e != nil {
		t.Fatal(e)
	}
	if b := badge(&l, "sw-all"); b.N != 0 || b.Max != 269 {
		t.Fatal("one owned platform is not release evidence")
	}
	for i := range l.Games {
		g := &l.Games[i]
		if !g.Exclusive("sw", false) {
			continue
		}
		kind := "physical"
		if !g.Physical {
			kind = "digital"
		}
		g.Copies = []Copy{unit("region-eu", "sw", kind), unit("region-jp", "sw", kind)}
		g.Copies[0].Edition = "EU"
		g.Copies[1].Edition = "JP"
	}
	l.Visible = []string{"sw-all", "sw-disc", "sw-disc", "invented"}
	if e := l.Validate(); e != nil || !slices.Equal(l.Visible, []string{"sw-all", "sw-disc"}) {
		t.Fatal(e, l.Visible)
	}
	for _, key := range []string{"sw-all", "sw-disc"} {
		b := badge(&l, key)
		if !b.Earned() || b.N != b.Max {
			t.Fatal(b)
		}
	}
	if e := l.RemoveCopy(10012, "region-eu"); e != nil {
		t.Fatal(e)
	}
	if !badge(&l, "sw-disc").Earned() {
		t.Fatal("second edition still owned")
	}
	if e := l.RemoveCopy(10012, "region-jp"); e != nil {
		t.Fatal(e)
	}
	if e := l.Validate(); e != nil || len(l.Visible) != 0 || badge(&l, "sw-all").N != badge(&l, "sw-all").Max-1 {
		t.Fatal(e, l.Visible)
	}
	g := l.Find(10006)
	g.Copies[0].Kind = "physical"
	if !errors.Is(l.Validate(), ErrInvalid) {
		t.Fatal("digital-only edition counted as physical")
	}
}
func TestRosterRefreshProtectsPersonalData(t *testing.T) {
	l := New("Example")
	g := l.Find(10041)
	g.Copies = []Copy{unit("switch", "sw", "digital")}
	g.Note = "keep this"
	g.Hrs = 42
	g.Rating = 8
	g.Description = "my description"
	g.Platforms = []string{"sw"}
	g.Art = 17
	g.Year = 1997
	l.Catalog()
	l.Catalog()
	if g.Exclusive("sw", false) || !slices.Contains(g.Platforms, "pc") || g.Year != 2020 || g.Note != "keep this" || g.Hrs != 42 || g.Rating != 8 || g.Description != "my description" || g.Art != 17 || len(l.Games) != len(catalog) {
		t.Fatal("roster reconciliation")
	}
	g2 := *g
	g2.Name = "My favourite exclusive"
	if e := l.Apply(Change{Games: []Game{g2}}); e == nil {
		t.Fatal("modified curated identity")
	}
}
func TestCorrectionPreservesEdition(t *testing.T) {
	l := New("Noa")
	g := l.Find(10001)
	c := unit("eu", "sw", "physical")
	c.Store = "Example"
	c.Price = "12.00"
	c.Photo = "/api/v1/photos/0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	g.Copies = []Copy{c}
	g.Hrs = 64
	g.Note = "private"
	l.Lists = []List{{ID: "weekend", Label: "Weekend", Games: []int{g.ID}}}
	l.Pins = []int{g.ID}
	l.Wish = []int{10012}
	if _, e := l.Reassign(g.ID, c.ID, 10013, ""); e == nil {
		t.Fatal("wrong platform")
	}
	if _, e := l.Reassign(g.ID, c.ID, 10006, ""); e == nil {
		t.Fatal("no physical edition")
	}
	if _, e := l.Reassign(g.ID, c.ID, 10012, ""); e != nil {
		t.Fatal(e)
	}
	if len(l.Pins)+len(l.Lists[0].Games)+len(l.Wish) != 0 || g.Note != "private" || g.Hrs != 64 || l.Find(10012).Copies[0] != c {
		t.Fatal("unexpected changes to the collection")
	}
}
func TestExistingCollectionAfterPlatformExpansion(t *testing.T) {
	l := New("Before")
	old := []string{"sw", "ps5", "xbox", "pc", "ps4", "3ds", "cube", "gba"}
	l.Games = slices.DeleteFunc(l.Games, func(g Game) bool { return g.ID >= 10042 && g.ID <= 10044 })
	entry, ok := idx.ByRef("Q124672125")
	if !ok {
		t.Fatal("source")
	}
	id := l.Next()
	g := FromSource(entry, id)
	g.Name = "My local label"
	g.Platforms = slices.Clone(old)
	g.Note = "stored note"
	g.Hrs = 83
	g.Rating = 9
	g.Cover = "/api/v1/photos/8032a186c57335f76996562ebc828791e27e9fd876f9712098c333cdf64b7354"
	for _, sys := range old {
		cp := unit("old-"+sys, sys, "physical")
		cp.Edition = "EU"
		g.Copies = append(g.Copies, cp)
	}
	previous := slices.Clone(g.Copies)
	l.Games = append(l.Games, g)
	l.Pins = []int{id}
	l.Lists = []List{{ID: "before", Label: "Keep", Games: []int{id}}}
	l.Visible = []string{"regular"}
	for range 3 {
		l.Catalog()
	}
	restored := l.Find(id)
	if err := l.Validate(); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(restored.Copies, previous) || len(restored.Platforms) != 9 || restored.Has("sw2", false) || !slices.Contains(restored.Platforms, "sw2") || restored.Name != g.Name || restored.Note != g.Note || restored.Hrs != g.Hrs || restored.Rating != g.Rating || restored.Cover != g.Cover || l.Pins[0] != id || l.Lists[0].Games[0] != id || len(l.Visible) != 1 || !badge(&l, "regular").Earned() || badge(&l, "regular").Max != 8 {
		t.Fatal("failed to preserve legacy data")
	}
	if l.FindSource("Q131767872").ID != 10042 || len(l.Games) != len(catalog)+1 {
		t.Fatal("repeated reconciliation")
	}
}

func TestEditionComparison(t *testing.T) {
	base := unit("original", "sw2", "physical")
	base.Edition = "Edición Nintendo Switch 2"
	other := base
	other.Edition = "Nintendo Switch 2 Edition"
	if CopyMatch(base, other) != "duplicate" {
		t.Fatal("translated edition")
	}
	other.Edition = ""
	if CopyMatch(base, other) != "possible_duplicate" {
		t.Fatal("missing edition")
	}
	other.Edition = "Japan"
	if CopyMatch(base, other) != "other_edition" {
		t.Fatal("edition")
	}
	other.Sys = "sw"
	if CopyMatch(base, other) != "other_copy" {
		t.Fatal("generation")
	}
	base = unit("alpha", "pc", "digital")
	base.Store = "Steam"
	other = base
	other.Store = "GOG"
	if CopyMatch(base, other) != "other_store" {
		t.Fatal("license")
	}
}
