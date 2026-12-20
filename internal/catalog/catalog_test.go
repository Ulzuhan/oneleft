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
