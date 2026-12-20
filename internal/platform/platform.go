// Package platform provides the stable identifiers shared by the catalogue,
// the web client and connected tools. A hardware revision is an alias unless
// games were released specifically for it.
package platform

import (
	_ "embed"
	"encoding/json"
	"slices"
	"strings"

	"github.com/Ulzuhan/oneleft/internal/catalog"
)

//go:embed systems.json
var data []byte

type System struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Short   string   `json:"short"`
	Family  string   `json:"family"`
	Kind    string   `json:"kind"`
	Aliases []string `json:"aliases"`
}

var registry, codes, names = build()

func key(s string) string { return strings.ReplaceAll(catalog.Normalize(s), " ", "") }
func build() (map[string]System, []string, map[string]string) {
	var all map[string]System
	if e := json.Unmarshal(data, &all); e != nil {
		panic(e)
	}
	ids := make([]string, 0, len(all))
	byName := map[string]string{}
	for id, s := range all {
		if key(id) != id || id == "" || s.Name == "" || s.Kind == "" || s.Family == "" || s.Short == "" {
			panic("invalid platform: " + id)
		}
		s.ID = id
		all[id] = s
		ids = append(ids, id)
		for _, name := range append([]string{id, s.Name, s.Short}, s.Aliases...) {
			k := key(name)
			if old, ok := byName[k]; ok && old != id {
				panic("ambiguous platform: " + name)
			}
			byName[k] = id
		}
	}
	slices.SortFunc(ids, func(a, b string) int {
		x, y := all[a], all[b]
		return strings.Compare(x.Family+" "+x.Name, y.Family+" "+y.Name)
	})
	return all, ids, byName
}

func Codes() []string      { return slices.Clone(codes) }
func Known(id string) bool { _, ok := registry[id]; return ok }

// Resolve accepts explicit codes and exact names only, never fuzzy matches.
// The original API reserves "xbox" for Series. Do not guess a generation
// from a photo labelled only "Xbox".
func Resolve(input string) (string, bool) {
	if Known(input) {
		return input, true
	}
	k := key(input)
	if k == "xbox" {
		return "", false
	}
	id, ok := names[k]
	return id, ok
}

func Search(query string) []System {
	q := key(query)
	found := []System{}
	rest := []System{}
	for _, code := range codes {
		s := registry[code]
		if q != "" && names[q] == code {
			found = append(found, s)
			continue
		}
		values := append([]string{s.ID, s.Name, s.Short, s.Family, s.Kind, s.Family + " " + s.Name}, s.Aliases...)
		if q == "" || slices.ContainsFunc(values, func(s string) bool { return strings.Contains(key(s), q) }) {
			rest = append(rest, s)
		}
	}
	return append(found, rest...)
}
