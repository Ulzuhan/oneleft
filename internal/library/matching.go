package library

import (
	"slices"
	"strings"

	metadata "github.com/Ulzuhan/oneleft/internal/catalog"
)

// Source IDs take precedence over homonyms. A manual record whose name
// matches an alias is a candidate for review, not proof of identity.
func (l *Library) Candidates(ref, title string) []int {
	if ref != "" {
		if g := l.FindSource(ref); g != nil {
			return []int{g.ID}
		}
	}
	key := metadata.TitleKey(title)
	if key == "" && ref == "" {
		return nil
	}
	var matches []int
	for i := range l.Games {
		g := &l.Games[i]
		if g.Source != "" && ref != "" {
			continue
		}
		if ref == "" && metadata.Matches(g.Source, key, true) || key != "" && metadata.TitleKey(g.Name) == key || ref != "" && metadata.Matches(ref, metadata.TitleKey(g.Name), true) {
			matches = append(matches, g.ID)
		}
	}
	return matches
}

func EditionKey(value string) string {
	key := Normalize(value)
	switch key {
	case "standard", "standard edition", "edicion estandar", "edition standard", "standardedition":
		return ""
	case "switch 2 edition", "nintendo switch 2 edition", "edicion nintendo switch 2", "edition nintendo switch 2", "edicion para nintendo switch 2", "edition pour nintendo switch 2":
		return "nintendo switch 2 edition"
	}
	return key
}

// Condition, private notes, photos, prices and dates are never identity keys.
// A store can distinguish two digital licenses but not two physical copies.
func CopyMatch(c Copy, other Copy) string {
	if c.Sys != other.Sys || c.Kind != other.Kind {
		return "other_copy"
	}
	a, b := EditionKey(c.Edition), EditionKey(other.Edition)
	if a != b {
		if a == "" || b == "" {
			return "possible_duplicate"
		}
		return "other_edition"
	}
	if c.Kind == "digital" {
		left, right := Normalize(c.Store), Normalize(other.Store)
		if left != right {
			if left == "" || right == "" {
				return "possible_duplicate"
			}
			return "other_store"
		}
	}
	return "duplicate"
}

func (g *Game) CheckCopy(copy Copy) string {
	if len(g.Copies) == 0 {
		return "first_copy"
	}
	order := []string{"other_copy", "other_store", "other_edition", "possible_duplicate", "duplicate"}
	rank := 0
	for _, c := range g.Copies {
		rank = max(rank, slices.Index(order, CopyMatch(c, copy)))
	}
	return order[rank]
}
func (g *Game) MatchesTitle(query string) bool {
	return query == "" || strings.Contains(metadata.TitleKey(g.Name), query) || metadata.Matches(g.Source, query, false)
}
