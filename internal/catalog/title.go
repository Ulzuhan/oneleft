package catalog

import (
	"regexp"
	"strings"
)

// The edition printed on a box is not part of the base game's title.
// Keep the actual punctuation and spelling when saving a manual record.
const Switch2Edition = "Nintendo Switch 2 Edition"

// A suffix is part of the edition in titles like Picross S+. A plus acting
// as a separator (Mario + Rabbids, 1+2) still behaves as punctuation.
var plusSuffix = regexp.MustCompile(`([\p{L}\p{N}])[+＋]($|[^\p{L}\p{N}+＋])`)

var sw2Label = regexp.MustCompile(`(?i)[\s(–—:·-]+(?:(?:edici[oó]n|[eé]dition)(?: para| pour)?\s+(?:nintendo\s+)?switch\s*2|(?:nintendo\s+)?switch\s*2[-\s]+(?:edition|[eé]dition|edici[oó]n))\s*\)?\s*$`)

func SplitTitle(title string) (string, string) {
	s := strings.TrimSpace(title)
	if hit := sw2Label.FindStringIndex(s); hit != nil && hit[0] > 0 {
		return strings.TrimSpace(s[:hit[0]]), Switch2Edition
	}
	return s, ""
}
func TitleKey(title string) string {
	base, _ := SplitTitle(title)
	return Normalize(base)
}

// Match a known label or translated alias without exposing the whole index.
func Matches(ref, normalized string, exact bool) bool {
	if ref == "" || normalized == "" {
		return false
	}
	x := entries()
	id, ok := x.ref[ref]
	if !ok {
		return false
	}
	labels := x.records[id].terms
	if !strings.Contains(labels, normalized) {
		return false
	}
	if !exact {
		return true
	}
	for label := range strings.SplitSeq(labels, "\x1f") {
		if label == normalized {
			return true
		}
	}
	return false
}

// Labels returns normalized names for matching manual entries during lookup.
func Labels(ref string) []string {
	x := entries()
	i, ok := x.ref[ref]
	if !ok {
		return nil
	}
	return strings.Split(x.records[i].terms, "\x1f")
}

var trailingYear = regexp.MustCompile(`^(.+?)\s+\(?(19[5-9]\d|20\d\d)\)?$`)

// A trailing year is an optional disambiguator. Always keep exact literal
// title matches, including titles that genuinely end in a four-digit number.
func QueryYear(query string) (string, string) {
	if m := trailingYear.FindStringSubmatch(strings.TrimSpace(query)); m != nil && len(TitleKey(m[1])) > 1 {
		return TitleKey(m[1]), m[2]
	}
	return "", ""
}
