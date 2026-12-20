package platform

import "testing"

func TestPlatformRegistry(t *testing.T) {
	ids := Codes()
	if len(ids) < 90 || len(ids) != len(Search("")) {
		t.Fatal("incomplete platform registry")
	}
	for _, id := range ids {
		p := registry[id]
		for _, name := range append([]string{id, p.Name, p.Short}, p.Aliases...) {
			v, ok := Resolve(name)
			if !ok || v != id {
				t.Fatalf("%q -> %q, expected %q", name, v, id)
			}
			if got := Search(name); len(got) == 0 || got[0].ID != id {
				t.Fatal("exact name should rank first", name)
			}
		}
	}
	for input, id := range map[string]string{"  Switch  2  ": "sw2", "NS2": "sw2", "NSW": "sw", "Gameboy": "gb", "Game Boy Advance": "gba", "PlayStation 1": "ps1", "PS 2": "ps2", "Sega Genesis": "md", "Xbox Original": "xbog", "Xbox Series X": "xbox", "XBox 360": "x360", "Xbox One": "xbone", "Nintendo 64": "n64", "PS Vita": "vita", "PlayStation VR2": "psvr2"} {
		if sys, ok := Resolve(input); !ok || sys != id {
			t.Fatal(input, sys)
		}
	}
	for _, name := range []string{"Nintendo", "PlayStation 7", "Xbox", "Switch 3", "X", "SW3", " "} {
		if _, ok := Resolve(name); ok {
			t.Fatalf("guessed %s", name)
		}
	}
	if len(Search("switch")) < 2 || len(Search("Xbox")) < 4 || len(Search("Sega")) < 6 {
		t.Fatal("incomplete family search")
	}
}
