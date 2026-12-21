package library

import (
	"net/url"
	"slices"
	"testing"

	idx "github.com/Ulzuhan/oneleft/internal/catalog"
)

func TestSwitchAuditScope(t *testing.T) {
	l := New("Collector")
	counts := map[string]int{}
	for id, ref := range references {
		if ref.Secondary == "" {
			continue
		}
		g, ok := idx.ByRef(id)
		if !ok || len(g.Platforms) != 1 || !slices.Contains([]string{"sw", "sw2"}, g.Platforms[0]) {
			t.Fatal("wrong audit population", id)
		}
		if ref.Source == ref.Secondary {
			t.Fatal("repeated link", id)
		}
		for _, source := range []string{ref.Source, ref.Secondary} {
			u, e := url.Parse(source)
			if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
				t.Fatal("invalid source", id)
			}
		}
		counts[g.Platforms[0]+"/"+ref.Format]++
		card := l.FindSource(id)
		if ref.ID == 0 {
			if card != nil || ref.Native != "" {
				t.Fatal("exclusion added a default game", id)
			}
			manual := FromSource(g, ManualStart)
			if manual.Exclusive("", false) {
				t.Fatal("excluded item affects goal", id)
			}
			continue
		}
		if card == nil || ref.ID < 10172 || ref.ID > 10337 || ref.ID != card.ID || g.Platforms[0] != ref.Native || card.Name != g.Name || ref.Region == "" {
			t.Fatal("unlinked game", id)
		}
	}
	for key, count := range map[string]int{"sw/download": 113, "sw/cartridge": 51, "sw/multi": 42, "sw/related": 7, "sw/subscription": 1, "sw/retired": 3, "sw2/download": 2} {
		if counts[key] != count {
			t.Fatalf("%s = %d, expected %d", key, counts[key], count)
		}
		delete(counts, key)
	}
	if len(counts) != 0 {
		t.Fatal(counts)
	}
	for sys, matches := range map[string]int{"sw": 310, "sw2": 31} {
		_, c, rows, total := idx.Review(sys, "", 0, 50)
		if !c.Compared || c.Matched != matches || total != 0 || len(rows) != 0 {
			t.Fatal("stale queue or lost coverage", sys)
		}
	}
}

func TestSwitchAuditPreservesV21(t *testing.T) {
	l := New("Collector")
	l.Games = slices.DeleteFunc(l.Games, func(g Game) bool { return g.ID > 10171 })
	for i := range l.Games {
		g := &l.Games[i]
		if !(g.Exclusive("sw", false) || g.Exclusive("sw2", false)) {
			continue
		}
		kind := "physical"
		if !g.Physical {
			kind = "digital"
		}
		g.Copies = []Copy{unit("legacy", g.Platforms[0], kind)}
	}
	entry, _ := idx.ByRef("Q133844728")
	mine := FromSource(entry, ManualStart)
	mine.Name, mine.Note, mine.Hrs = "My Mouse Work", "do not overwrite", 8
	mine.Copies = []Copy{unit("owned", "sw2", "digital")}
	mine.Copies[0].Store = "My eShop"
	l.Games = append(l.Games, mine)
	l.Pins = []int{mine.ID}
	l.Lists = []List{{ID: "own", Label: "Co-op", Games: []int{mine.ID}}}
	stamp := Milestone{At: 1760030000, Target: 21, Selection: "2026.12-3"}
	l.Milestones = map[string]Milestone{"sw-disc": stamp}
	for range 2 {
		l.PreserveV21Goals()
		l.Catalog()
		if e := l.Validate(); e != nil {
			t.Fatal(e)
		}
	}
	for k, old := range map[string]int{"sw-all": 105, "sw2-all": 25, "sw2-disc": 19} {
		m := l.Milestones[k]
		if !m.Undated(k) || m.Target != old || m.Selection != "2026.12-5" {
			t.Fatal("lost previous milestone", k, m)
		}
	}
	got := l.FindSource(mine.Source)
	if got == nil || got.ID != mine.ID || got.Name != mine.Name || got.Note != mine.Note || got.Hrs != 8 || !slices.Equal(got.Copies, mine.Copies) || l.Milestones["sw-disc"] != stamp || l.Pins[0] != got.ID || l.Lists[0].Games[0] != got.ID {
		t.Fatal("lost existing game data or owner milestone")
	}
	for key, n := range map[string]int{"sw-all": 105, "sw-disc": 97, "sw2-all": 26, "sw2-disc": 19} {
		if b := badge(&l, key); b.N != n || b.Earned() != (key == "sw2-disc") {
			t.Fatal("duplicate ownership or false award", b)
		}
	}
	l.Milestones = nil
	l.Find(10001).Copies = nil
	l.PreserveV21Goals()
	for _, k := range []string{"sw-all", "sw-disc"} {
		if _, ok := l.Milestones[k]; ok {
			t.Fatal("incomplete set received old milestone", k)
		}
	}
}

func TestDifferentPicrossAndPhysicalFormats(t *testing.T) {
	l := New("Collector")
	for _, q := range []struct{ title, ref string }{{"Picross S", "Q55098949"}, {"PICROSS S+", "Q135213563"}, {"Picross S Plus", "Q135213563"}, {"Picross S＋", "Q135213563"}} {
		ids := l.Candidates("", q.title)
		if len(ids) != 1 || l.Find(ids[0]).Source != q.ref {
			t.Fatal("misleading duplicate", q, ids)
		}
	}
	if idx.TitleKey("1+2 Double Pack") != idx.TitleKey("1 2 Double Pack") || idx.TitleKey("Mario + Rabbids") != idx.TitleKey("Mario Rabbids") {
		t.Fatal("plus as a separator changed")
	}
	for ref, want := range map[string]string{"Q110247698": "code", "Q110039746": "code", "Q131152129": "code", "Q98844808": "other"} {
		g := l.FindSource(ref)
		if g == nil || g.BoxMedium() != want || g.Exclusive("sw", true) {
			t.Fatal(ref)
		}
		g.Copies = []Copy{unit("box", "sw", "physical")}
		g.Copies[0].Medium = want
		if g.Validate() != nil || !g.Collected("sw", false) {
			t.Fatal("cannot register packaging", ref)
		}
		bad := g.Copies[0]
		bad.Medium = "cartridge"
		if g.CanRecordPhysical(bad.Medium) {
			t.Fatal("download promoted to cartridge")
		}
	}
	if badge(&l, "sw-disc").N != 0 || badge(&l, "sw-all").N != 4 {
		t.Fatal("packaging counted as a physical game")
	}
	for _, pair := range [][2]string{{"Q105601536", "Q105601387"}, {"Q119831495", "Q119831529"}} {
		a, b := l.FindSource(pair[0]), l.FindSource(pair[1])
		x, _ := a.Reference()
		y, _ := b.Reference()
		if !a.Physical || !b.Physical || x.SharedCard != b.Name || y.SharedCard != a.Name {
			t.Fatal("shared card", pair)
		}
	}
}
