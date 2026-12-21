// Package catalog is an offline, read-only index of structured CC0 facts.
// An index hit is a suggestion, never evidence of exclusivity or ownership.
package catalog

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

//go:embed games.tsv.gz
var compressed []byte

type Entry struct {
	Ref       string   `json:"wikidata"`
	Name      string   `json:"name"`
	Year      int      `json:"year"`
	Platforms []string `json:"platforms"`
	Genre     string   `json:"genre"`
	Studio    string   `json:"studio"`
	Art       int      `json:"art"`
	Match     string   `json:"match,omitempty"`
}

type record struct{ raw, terms string }
type index struct {
	records []record
	ref     map[string]int
	steam   map[int64]int
}

func Normalize(s string) string {
	if strings.ContainsAny(s, "+＋") {
		s = plusSuffix.ReplaceAllString(s, "$1 plus $2")
	}
	return strings.Join(strings.Fields(strings.Map(func(c rune) rune {
		if unicode.IsMark(c) {
			return -1
		}
		if unicode.IsNumber(c) || unicode.IsLetter(c) {
			return unicode.ToLower(c)
		}
		return ' '
	}, norm.NFD.String(s))), " ")
}

// Supplement missing regional release names without changing the CC0
// source file, its checksum or a player's preferred title.
var regionalTitles = map[string][]string{
	"Q133567956": {"Rhythm Tengoku Miracle Stars"},
	"Q105100597": {"Buddy Mission BOND", "バディミッション BOND"},
	"Q28312055":  {"Snipperclips Cut It Out Together", "Snipperclips Zusammen schneidet man am besten ab"},
	"Q85879320":  {"Brain Training del Dr. Kawashima para Nintendo Switch", "Programme d’entraînement cérébral du Dr Kawashima pour Nintendo Switch", "Dr. Kawashimas Gehirn-Jogging für Nintendo Switch"},
	"Q54497780":  {"Pokémon Let's Go Pikachu", "Pokémon Let's Go Pikachu!"},
	"Q54498208":  {"Pokémon Let's Go Évoli", "Pokémon Let's Go Evoli", "Pokémon Let's Go Eevee"},
	"Q61951031":  {"Pokémon Schwert"},
	"Q61951086":  {"Pokémon Schild"},
	"Q81650917":  {"Pokémon Mystery Dungeon Retterteam DX", "Pokémon Donjon Mystère Équipe de Secours DX"},
	"Q111031687": {"Pokémon Violet"},
	"Q119833218": {"Pokémon Detective Pikachu Returns", "Pokémon Detective Pikachu El regreso"},
	"Q123378185": {"Pokémon Pokkén Tournament DX"},
	"Q127328367": {"Emio El Sonriente Famicom Detective Club", "Emio Der lächelnde Mann Famicom Detective Club"},
	"Q108382102": {"Big Brain Academy Kopf an Kopf"},
}
var entries = sync.OnceValue(func() *index {
	r, e := gzip.NewReader(bytes.NewReader(compressed))
	if e != nil {
		panic(e)
	}
	defer r.Close()
	x := &index{records: make([]record, 0, 125000), ref: make(map[string]int, 125000), steam: make(map[int64]int, 110000)}
	scan := bufio.NewScanner(r)
	for scan.Scan() {
		row := scan.Text()
		a := strings.Split(row, "\t")
		if len(a) < 7 {
			panic("invalid game record")
		}
		// The CC0 snapshot links this game to unrelated console releases.
		// Correct discovery and filtering while retaining any saved copy data.
		if a[0] == "Q105552962" {
			a[2] = "sw"
			a[3] = "sport"
			a[4] = "Camelot Software Planning"
			row = strings.Join(a, "\t")
		}
		i := len(x.records)
		x.ref[a[0]] = i
		for _, key := range strings.Split(a[5], ",") {
			if key == "" {
				continue
			}
			v, err := strconv.ParseInt(key, 10, 64)
			if err != nil {
				panic(err)
			}
			if _, ok := x.steam[v]; ok {
				x.steam[v] = -1
			} else {
				x.steam[v] = i
			}
		}
		for _, name := range regionalTitles[a[0]] {
			if !slices.Contains(a[6:], name) {
				a = append(a, name)
				row += "\t" + name
			}
		}
		keys := a[6:]
		for j := range keys {
			keys[j] = Normalize(keys[j])
		}
		x.records = append(x.records, record{row, strings.Join(keys, "\x1f")})
	}
	if e = scan.Err(); e != nil {
		panic(e)
	}
	return x
})

func Size() int { return len(entries().records) }
func art(genre string, id int) int {
	switch genre {
	case "racing":
		return []int{2, 12, 17, 21}[id%4]
	case "rpg":
		return []int{4, 8, 16, 25}[id%4]
	case "platformer":
		return []int{5, 11, 24, 26}[id%4]
	case "adventure":
		return []int{1, 3, 6, 8, 13, 15, 24, 30}[id%8]
	case "sport":
		return []int{17, 29}[id%2]
	case "puzzle":
		return []int{7, 14, 18, 25}[id%4]
	case "action":
		return []int{4, 6, 10, 16, 23, 27}[id%6]
	case "sim":
		return []int{5, 7, 15, 24}[id%4]
	default:
		return id % 32
	}
}
func (r record) entry(query string) Entry {
	a := strings.Split(r.raw, "\t")
	id, _ := strconv.Atoi(a[0][1:])
	year, _ := strconv.Atoi(a[1])
	v := Entry{Ref: a[0], Name: a[6], Year: year, Genre: a[3], Platforms: strings.Split(a[2], ","), Studio: a[4], Art: art(a[3], id)}
	if query != "" && !strings.Contains(Normalize(v.Name), query) {
		for _, label := range a[7:] {
			if strings.Contains(Normalize(label), query) {
				v.Match = label
				break
			}
		}
	}
	return v
}
func ByRef(ref string) (Entry, bool) {
	if ref == "" {
		return Entry{}, false
	}
	x := entries()
	i, ok := x.ref[ref]
	if !ok {
		return Entry{}, false
	}
	return x.records[i].entry(""), true
}

// MatchSteam requires both a unique AppID and a matching name or known alias.
// A mismatched or incomplete file is never trusted to identify a release.
func MatchSteam(app int64, title string) (Entry, bool) {
	x := entries()
	i, ok := x.steam[app]
	if !ok || i < 0 {
		return Entry{}, false
	}
	row := x.records[i]
	k := Normalize(title)
	if k == "" || !slices.Contains(strings.Split(row.terms, "\x1f"), k) {
		return Entry{}, false
	}
	return row.entry(k), true
}

func Search(query, system string, offset, limit int) ([]Entry, int) {
	q := TitleKey(query)
	base, year := QueryYear(query)
	output := []Entry{}
	if q == "" || offset < 0 || limit <= 0 {
		return output, 0
	}
	x := entries()
	// Exact title, translated title, prefix and substring. Keep only enough
	// candidates to page the requested range, even for common short queries.
	groups := [5][]int{}
	count := 0
	for i, r := range x.records {
		match := q
		if !strings.Contains(r.terms, q) {
			if year == "" || !strings.Contains(r.terms, base) || strings.SplitN(r.raw, "\t", 3)[1] != year {
				continue
			}
			match = base
		}
		if system != "" {
			platforms := strings.SplitN(r.raw, "\t", 4)[2]
			if !slices.Contains(strings.Split(platforms, ","), system) {
				continue
			}
		}
		rank := 4
		for j, name := range strings.Split(r.terms, "\x1f") {
			if name == match {
				rank = min(rank, min(j, 1))
				break
			}
			if strings.HasPrefix(name, match) {
				rank = min(rank, 2)
			} else if strings.Contains(name, " "+match) {
				rank = min(rank, 3)
			}
		}
		if len(groups[rank]) < offset+limit {
			groups[rank] = append(groups[rank], i)
		}
		count++
	}
	for _, group := range groups {
		for _, id := range group {
			if offset > 0 {
				offset--
				continue
			}
			if len(output) >= limit {
				return output, count
			}
			key := q
			if year != "" && !strings.Contains(x.records[id].terms, q) {
				key = base
			}
			output = append(output, x.records[id].entry(key))
		}
	}
	return output, count
}

// Aliases are generated when opening the library. They are never personal tags.
func Aliases(ref string) []string {
	if ref == "" {
		return nil
	}
	x := entries()
	i, ok := x.ref[ref]
	if !ok {
		return nil
	}
	fields := strings.Split(x.records[i].raw, "\t")[6:]
	return fields[:min(len(fields), 12)]
}
