package catalog

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"slices"
	"testing"
)

func TestDataIntegrity(t *testing.T) {
	raw, e := os.ReadFile("release.json")
	if e != nil {
		t.Fatal(e)
	}
	var stats struct {
		Titles            int
		UnambiguousAppIDs int
		SHA256            string
	}
	if e := json.Unmarshal(raw, &stats); e != nil {
		t.Fatal(e)
	}
	r, e := gzip.NewReader(bytes.NewReader(compressed))
	if e != nil {
		t.Fatal(e)
	}
	h := sha256.New()
	if _, e = io.Copy(h, r); e != nil {
		t.Fatal(e)
	}
	r.Close()
	if hex.EncodeToString(h.Sum(nil)) != stats.SHA256 || Size() != stats.Titles || len(entries().ref) != Size() {
		t.Fatal("index changed")
	}
	n := 0
	for _, i := range entries().steam {
		if i >= 0 {
			n++
		}
	}
	if n != stats.UnambiguousAppIDs {
		t.Fatal(n)
	}
}
func TestLookupAndAliases(t *testing.T) {
	for _, v := range []struct{ term, sys, want string }{
		{"máriO kart 8 deluxe", "sw", "Q28321447"}, {"Metroid 5", "", "Q17006956"}, {"Hades", "pc", "Q59756366"}, {"Knack II", "ps4", "Q28127331"},
	} {
		rows, count := Search(v.term, v.sys, 0, 10)
		if count == 0 || rows[0].Ref != v.want {
			t.Fatal(v, count, rows)
		}
	}
	if _, ok := MatchSteam(1145360, "Not Hades"); ok {
		t.Fatal("stale title")
	}
	correct, ok := MatchSteam(1145360, "Hadès")
	if !ok || correct.Ref != "Q59756366" || !slices.Contains(correct.Platforms, "sw") {
		t.Fatal("failed accent-insensitive match")
	}
	correct.Platforms[0] = "test"
	fresh, _ := ByRef(correct.Ref)
	if slices.Contains(fresh.Platforms, "test") {
		t.Fatal("mutable search record")
	}
	first, n := Search("Super", "sw", 0, 5)
	next, m := Search("Super", "sw", 5, 5)
	if n != m || len(first) != 5 || len(next) != 5 || first[0].Ref == next[0].Ref {
		t.Fatal("page navigation")
	}
}
func BenchmarkSearch(b *testing.B) {
	Size()
	b.ResetTimer()
	for b.Loop() {
		Search("mario kart", "sw", 0, 8)
	}
}
func TestSwitchEditionsAndRetro(t *testing.T) {
	for _, title := range []string{"Pokémon Legends: Z-A (Nintendo Switch 2 Edition)", "Leyendas Pokémon Z-A – Edición para Nintendo Switch 2", "Pokémon-Legenden: Z-A – Nintendo Switch 2-Edition", "Légendes Pokémon : Z-A – Édition Nintendo Switch 2"} {
		base, ed := SplitTitle(title)
		rows, _ := Search(title, "sw2", 0, 5)
		if ed != Switch2Edition || len(rows) == 0 || rows[0].Ref != "Q124672125" || !slices.Contains(rows[0].Platforms, "sw") || !Matches(rows[0].Ref, Normalize(base), true) {
			t.Fatal("localized edition", title, base, ed, rows)
		}
	}
	for _, v := range []struct{ q, sys, ref string }{
		{"Mario Kart World", "sw2", "Q131767872"},
		{"Dynasty Warriors: Origins", "sw2", "Q126199525"},
		{"Mario Kart World", "sw", ""},
		{"Sonic the Hedgehog", "md", "*"},
		{"Super Mario World", "snes", "*"},
		{"Gran Turismo", "ps1", "*"},
		{"Tetris", "gb", "*"},
	} {
		rows, n := Search(v.q, v.sys, 0, 5)
		if v.ref == "" && n != 0 || v.ref != "" && (n == 0 || v.ref != "*" && rows[0].Ref != v.ref) {
			t.Fatal(v, rows)
		}
	}
}
func TestSearchByYearAndAlias(t *testing.T) {
	for _, s := range []string{"Leyendas Pokémon Z-A 2025", "Pokémon Legends Z-A (2025)"} {
		rows, n := Search(s, "sw2", 0, 10)
		if n < 1 || rows[0].Ref != "Q124672125" {
			t.Fatal(s, n)
		}
	}
	if _, n := Search("Leyendas Pokémon Z-A (1994)", "sw2", 0, 10); n > 0 {
		t.Fatal("year ignored")
	}
}
func TestReviewedSwitchPlatformAndAliases(t *testing.T) {
	for q, ref := range map[string]string{"Mario Golf Super Rush": "Q105552962", "Rhythm Paradise Groove": "Q133567956", "Rhythm Heaven Groove": "Q133567956", "Brain Training del Dr. Kawashima": "Q85879320", "Snipperclips Cut It Out Together": "Q28312055"} {
		rows, total := Search(q, "sw", 0, 1)
		if total < 1 || len(rows) != 1 || rows[0].Ref != ref {
			t.Fatal(q, rows)
		}
	}
	for _, sys := range []string{"ps5", "x360", "pc"} {
		rows, _ := Search("Mario Golf Super Rush", sys, 0, 20)
		for _, v := range rows {
			if v.Ref == "Q105552962" {
				t.Fatal(sys)
			}
		}
	}
}
