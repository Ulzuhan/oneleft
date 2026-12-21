// Package library is the single set of collection and challenge rules shared by
// the browser, manual imports and the MCP server.
package library

import (
	_ "embed"
	"encoding/csv"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	metadata "github.com/Ulzuhan/oneleft/internal/catalog"
	"github.com/Ulzuhan/oneleft/internal/platform"
)

var Systems = platform.Codes()
var Statuses = []string{"playing", "pending", "completed", "paused", "mastered", "dropped"}
var genres = []string{"adventure", "mystery", "racing", "explore", "rpg", "sim", "action", "puzzle", "platformer", "strategy", "sport", "unknown"}

const Release = "2026.12-6"
const ManualStart = 100000

var ErrInvalid = errors.New("invalid")
var ErrConflict = errors.New("conflict")

type Copy struct {
	Details
	ID        string `json:"id"`
	Sys       string `json:"sys"`
	Kind      string `json:"kind"`
	Price     string `json:"price"`
	Store     string `json:"store"`
	Edition   string `json:"edition"`
	Date      string `json:"date"`
	Condition string `json:"condition"`
	Photo     string `json:"photo,omitempty"`
}
type Steam struct {
	AppID   int64  `json:"appid"`
	Minutes int    `json:"minutes"`
	CopyID  string `json:"copyId"`
}
type Game struct {
	ArtChosen   bool     `json:"artChosen,omitempty"`
	Cover       string   `json:"cover,omitempty"`
	Source      string   `json:"wikidata,omitempty"`
	ID          int      `json:"id"`
	Touched     int64    `json:"touched,omitempty"`
	Name        string   `json:"name"`
	Art         int      `json:"art"`
	Platforms   []string `json:"platforms"`
	Verified    bool     `json:"verified"`
	Physical    bool     `json:"physical"`
	Year        int      `json:"year"`
	Genre       string   `json:"genre"`
	Studio      string   `json:"studio"`
	Duration    int      `json:"duration"`
	Description string   `json:"description,omitempty"`
	Copies      []Copy   `json:"copies"`
	State       string   `json:"state"`
	Hrs         float64  `json:"hrs"`
	Rating      int      `json:"rating"`
	Note        string   `json:"note"`
	Review      string   `json:"review"`
	Fav         bool     `json:"fav"`
	Steam       *Steam   `json:"steam,omitempty"`
}
type List struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Games []int  `json:"games"`
}
type Library struct {
	Focus      string               `json:"focus,omitempty"`
	Milestones map[string]Milestone `json:"milestones,omitempty"`
	Games      []Game               `json:"games"`
	Pins       []int                `json:"pins"`
	Lists      []List               `json:"lists"`
	Bio        string               `json:"bio"`
	Alias      string               `json:"alias"`
	Visible    []string             `json:"visibleBadges"`
	Wish       []int                `json:"wish"`
}
type Change struct {
	Focus    *string   `json:"focus,omitempty"`
	Remember bool      `json:"remember,omitempty"`
	Version  int       `json:"version"`
	Games    []Game    `json:"games"`
	Pins     *[]int    `json:"pins,omitempty"`
	Lists    *[]List   `json:"lists,omitempty"`
	Bio      *string   `json:"bio,omitempty"`
	Alias    *string   `json:"alias,omitempty"`
	Visible  *[]string `json:"visibleBadges,omitempty"`
	Wish     *[]int    `json:"wish,omitempty"`
}
type Badge struct {
	Key  string `json:"key"`
	Type string `json:"type"`
	Sys  string `json:"sys,omitempty"`
	N    int    `json:"n"`
	Max  int    `json:"max"`
}

func (b Badge) Earned() bool { return b.Max > 0 && b.N >= b.Max }

//go:embed editions.csv
var editions string
var catalog []Game
var canonical = map[int]Game{}

func init() {
	rows, err := csv.NewReader(strings.NewReader(editions)).ReadAll()
	if err != nil {
		panic(err)
	}
	integer := func(s string) int {
		n, e := strconv.Atoi(s)
		if e != nil {
			panic(e)
		}
		return n
	}
	for _, row := range rows[1:] {
		g := Game{Source: row[8], ID: integer(row[0]), Name: row[7], Art: integer(row[6]), Platforms: strings.Split(row[1], "|"), Verified: true, Physical: row[2] == "true", Year: integer(row[3]), Genre: row[4], Studio: row[5], State: "pending", Copies: []Copy{}}
		if _, ok := canonical[g.ID]; ok || g.ID < 10000 || g.ID >= ManualStart {
			panic("bad edition")
		}
		catalog = append(catalog, g)
		canonical[g.ID] = g
	}
}
func New(alias string) Library {
	l := Library{Alias: alias, Pins: []int{}, Visible: []string{}, Wish: []int{}, Lists: []List{}}
	l.Catalog()
	return l
}

// Reconcile with the current edition roster, including retired exclusives.
// A player's personal titles and their copies are never used as release evidence.
func (l *Library) Catalog() {
	present := map[int]bool{}
	covered := map[string]bool{}
	for i := range l.Games {
		g := &l.Games[i]
		present[g.ID] = true
		c, ok := canonical[g.ID]
		g.Verified = ok
		g.Physical = ok && c.Physical
		if ok {
			if g.Source == "" {
				g.Genre = c.Genre
				g.Art = c.Art
			}
			g.Source = c.Source
			g.Name = c.Name
			g.Platforms = slices.Clone(c.Platforms)
			g.Year = c.Year
			g.Studio = c.Studio
		} else if g.Source != "" {
			if ref, ok := g.release(); ok {
				covered[g.Source] = true
				g.Physical = ref.Physical
				for _, sys := range ref.Platforms {
					if !slices.Contains(g.Platforms, sys) {
						g.Platforms = append(g.Platforms, sys)
					}
				}
			}
			// Refresh available systems only. Preserve all copy data and manual
			// corrections, including systems missing from the current index.
			if entry, known := metadata.ByRef(g.Source); known {
				for _, sys := range entry.Platforms {
					if !slices.Contains(g.Platforms, sys) {
						g.Platforms = append(g.Platforms, sys)
					}
				}
			}
		}
	}
	for _, g := range catalog {
		if !present[g.ID] && !covered[g.Source] {
			g.Platforms = slices.Clone(g.Platforms)
			l.Games = append(l.Games, g)
		}
	}
}
func (l *Library) Next() int {
	n := ManualStart
	for i := range l.Games {
		n = max(n, l.Games[i].ID+1)
	}
	return n
}
func (l *Library) Find(id int) *Game {
	for i := range l.Games {
		if l.Games[i].ID == id {
			return &l.Games[i]
		}
	}
	return nil
}
func (g *Game) Has(sys string, physical bool) bool {
	for _, c := range g.Copies {
		if (sys == "" || c.Sys == sys) && (!physical || c.Kind == "physical") {
			return true
		}
	}
	return false
}
func (g *Game) Exclusive(sys string, physical bool) bool {
	c, ok := g.release()
	return ok && len(c.Platforms) == 1 && (sys == "" || sys == c.Platforms[0]) && (!physical || c.Physical)
}
func (l *Library) Badges() []Badge {
	out := make([]Badge, 0, len(Systems)*2+4)
	bins := make(map[string]int, len(Systems))
	for _, sys := range Systems {
		bins[sys] = len(out)
		out = append(out, Badge{Key: sys + "-all", Type: "set", Sys: sys}, Badge{Key: sys + "-disc", Type: "physical", Sys: sys})
	}
	n, p, s := 0, 0, 0
	hardware := map[string]bool{}
	for i := range l.Games {
		g := &l.Games[i]
		if len(g.Copies) > 0 {
			n++
			if g.Has("", true) {
				s++
			}
			if g.State == "completed" || g.State == "mastered" {
				p++
			}
			for _, c := range g.Copies {
				hardware[c.Sys] = true
			}
		}
		if !g.Exclusive("", false) {
			continue
		}
		entry, _ := g.release()
		sys := entry.Platforms[0]

		for j := 0; j <= 1; j++ {
			if j == 1 && !entry.Physical {
				continue
			}
			b := &out[bins[sys]+j]
			b.Max++
			if g.Collected(sys, j == 1) {
				b.N++
			}
		}
	}
	return append(out, Badge{"big", "big", "", n, 1000}, Badge{"played", "played", "", p, 250}, Badge{"shelf", "shelf", "", s, 500}, Badge{"regular", "regular", "", min(len(hardware), 8), 8})
}

// Empty platform selections are not challenges. Do not send them to a client.
func (l *Library) Goals() []Badge {
	return slices.DeleteFunc(l.Badges(), func(b Badge) bool { return b.Max == 0 })
}
func (l *Library) Titles(scope string) (result []int, ok bool) {
	switch scope {
	case "profile":
		return l.Pins, true
	case "wish":
		return l.Wish, true
	case "favorites":
		result = []int{}
		for i := range l.Games {
			g := &l.Games[i]
			if g.Fav && len(g.Copies) > 0 {
				result = append(result, g.ID)
			}
		}
		return result, true
	}
	for _, list := range l.Lists {
		if list.ID == scope {
			return list.Games, true
		}
	}
	return nil, false
}
func Normalize(s string) string { return metadata.Normalize(s) }
func FromSource(entry metadata.Entry, id int) Game {
	return Game{ID: id, Name: entry.Name, Art: entry.Art, Platforms: slices.Clone(entry.Platforms), Genre: entry.Genre, Studio: entry.Studio, Year: entry.Year, State: "pending", Copies: []Copy{}, Source: entry.Ref}
}
func (l *Library) FindSource(ref string) *Game {
	if ref == "" {
		return nil
	}
	for i := range l.Games {
		if l.Games[i].Source == ref {
			return &l.Games[i]
		}
	}
	return nil
}
func Bounded(s string, n int) bool {
	return utf8.ValidString(s) && utf8.RuneCountInString(s) <= n && strings.IndexFunc(s, func(c rune) bool { return unicode.IsControl(c) && c != '\n' && c != '\t' }) < 0
}
func Title(s string, n int) bool {
	return Bounded(s, n) && strings.TrimSpace(s) != "" && !strings.ContainsAny(s, "\n\t")
}

var sourcePattern = regexp.MustCompile("^Q[1-9][0-9]{0,11}$")
var identifier = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,72}$`)
var pricePattern = regexp.MustCompile(`^[0-9]{1,6}(\.[0-9]{1,2})?$`)
var photoPattern = regexp.MustCompile(`^/api/v1/photos/[0-9a-f]{64}$`)

func (c *Copy) valid() bool {
	if !identifier.MatchString(c.ID) || !platform.Known(c.Sys) || !slices.Contains([]string{"physical", "digital"}, c.Kind) || !slices.Contains([]string{"", "new", "mint", "good", "wear"}, c.Condition) || !c.Details.valid(c.Kind) {
		return false
	}
	if !Bounded(c.Store, 80) || !Bounded(c.Edition, 100) || c.Photo != "" && (c.Kind != "physical" || !photoPattern.MatchString(c.Photo)) {
		return false
	}
	if c.Price != "" {
		n, e := strconv.ParseFloat(c.Price, 64)
		if e != nil || !pricePattern.MatchString(c.Price) || n > 999999 {
			return false
		}
	}
	if c.Date != "" {
		d, e := time.Parse(time.DateOnly, c.Date)
		if e != nil || d.Year() < 1950 || d.Year() > 2099 {
			return false
		}
	}
	return true
}
func (g *Game) Validate() error {
	if g.Cover != "" && !photoPattern.MatchString(g.Cover) {
		return ErrInvalid
	}
	if g.ID < 1 || g.ID > 1_000_000_000 || !Title(g.Name, 240) || g.Art < 0 || g.Art > 31 || len(g.Platforms) < 1 || len(g.Platforms) > len(Systems) || g.Copies == nil || len(g.Copies) > 100 || g.Year != 0 && (g.Year < 1950 || g.Year > 2099) || !slices.Contains(genres, g.Genre) || !Bounded(g.Studio, 110) || g.Duration < 0 || g.Duration > 9999 || !Bounded(g.Description, 800) || !slices.Contains(Statuses, g.State) || g.Hrs < 0 || g.Hrs > 1_000_000 || g.Rating < 0 || g.Rating > 10 || !Bounded(g.Note, 1000) || !Bounded(g.Review, 210) {
		return ErrInvalid
	}
	seen := map[string]bool{}
	for _, sys := range g.Platforms {
		if !platform.Known(sys) || seen[sys] {
			return ErrInvalid
		}
		seen[sys] = true
	}
	ids := map[string]bool{}
	for _, c := range g.Copies {
		if !c.valid() || ids[c.ID] || !seen[c.Sys] || c.Kind == "physical" && !g.CanRecordPhysical(c.Medium) {
			return ErrInvalid
		}
		ids[c.ID] = true
	}
	if g.Steam != nil {
		if g.Steam.AppID <= 0 || g.Steam.AppID > 4294967295 || g.Steam.Minutes < 0 || g.Steam.Minutes > 60000000 || !slices.ContainsFunc(g.Copies, func(c Copy) bool {
			return c.ID == g.Steam.CopyID && c.Sys == "pc" && c.Kind == "digital" && strings.EqualFold(c.Store, "Steam")
		}) {
			return ErrInvalid
		}
	}
	return nil
}
func (l *Library) Validate() error {
	if l.Focus != "" && !platform.Known(l.Focus) {
		return ErrInvalid
	}
	if len(l.Games) > 50000 || len(l.Games) < len(catalog) || len(l.Lists) > 250 || len(l.Pins) > 5000 || len(l.Visible) > 24 || !Title(l.Alias, 32) || !Bounded(l.Bio, 200) || l.Pins == nil || l.Wish == nil || l.Lists == nil || l.Visible == nil {
		return ErrInvalid
	}
	ids := map[int]bool{}
	steam := map[int64]bool{}
	sources := map[string]bool{}
	for i := range l.Games {
		g := &l.Games[i]
		if _, ok := ids[g.ID]; ok {
			return ErrInvalid
		}
		if e := g.Validate(); e != nil {
			return fmt.Errorf("game %d: %w", g.ID, e)
		}
		if g.Source != "" {
			if sources[g.Source] {
				return ErrConflict
			}
			if !sourcePattern.MatchString(g.Source) {
				return ErrInvalid
			}
			sources[g.Source] = true
		}
		if g.Steam != nil {
			if steam[g.Steam.AppID] {
				return ErrConflict
			}
			steam[g.Steam.AppID] = true
		}
		ids[g.ID] = len(g.Copies) > 0
	}
	for k, c := range canonical {
		if _, ok := ids[k]; !ok && (k <= 10044 || !sources[c.Source]) {
			return ErrInvalid
		}
	}
	check := func(items []int, owned bool) bool {
		seen := map[int]bool{}
		for _, id := range items {
			has, ok := ids[id]
			if !ok || has != owned || seen[id] {
				return false
			}
			seen[id] = true
		}
		return true
	}
	if !check(l.Pins, true) || !check(l.Wish, false) {
		return ErrInvalid
	}
	seen := map[string]bool{"profile": true, "favorites": true, "wish": true}
	for _, s := range l.Lists {
		if !identifier.MatchString(s.ID) || strings.HasPrefix(s.ID, "sys-") || seen[s.ID] || !Title(s.Label, 55) || s.Games == nil || !check(s.Games, true) {
			return ErrInvalid
		}
		seen[s.ID] = true
	}
	wins := map[string]bool{}
	for _, b := range l.Badges() {
		if b.Earned() {
			wins[b.Key] = true
		}
	}
	l.Visible = slices.DeleteFunc(l.Visible, func(s string) bool {
		if !wins[s] {
			return true
		}
		delete(wins, s)
		return false
	})
	return nil
}
func (l *Library) Apply(c Change) error {
	if len(c.Games) > 100 {
		return ErrInvalid
	}
	next := l.Next()
	seen := map[int]bool{}
	for _, g := range c.Games {
		if seen[g.ID] {
			return ErrInvalid
		}
		seen[g.ID] = true
		old := l.Find(g.ID)
		if old == nil {
			if g.ID != next || g.Steam != nil || g.Verified {
				return ErrInvalid
			}
			next++
			l.Games = append(l.Games, Game{})
			old = &l.Games[len(l.Games)-1]
		}
		if cg, ok := canonical[g.ID]; ok {
			if !slices.Equal(cg.Platforms, g.Platforms) || cg.Name != g.Name || cg.Year != g.Year || cg.Studio != g.Studio {
				return ErrInvalid
			}
			g.Verified = true
			g.Source = cg.Source
			g.Physical = cg.Physical
		} else {
			g.Verified = false
			g.Physical = false
			if reviewed, ok := g.release(); ok {
				g.Physical = reviewed.Physical
			}
			if g.Source != "" && g.Source != old.Source {
				if _, ok := metadata.ByRef(g.Source); !ok {
					return ErrInvalid
				}
			}
		}
		if old.Steam == nil && g.Steam != nil {
			return ErrInvalid
		}
		if old.Steam != nil {
			if g.Steam != nil && *old.Steam != *g.Steam {
				return ErrInvalid
			}
			g.Steam = old.Steam
			if !slices.ContainsFunc(g.Copies, func(c Copy) bool { return c.ID == old.Steam.CopyID }) {
				g.Steam = nil
			}
		}
		for i := range g.Copies {
			cp := &g.Copies[i]
			if idx := slices.IndexFunc(old.Copies, func(o Copy) bool { return o.ID == cp.ID }); idx >= 0 {
				if old.Copies[idx].Added > 0 && cp.Added == 0 {
					return ErrConflict
				}
				cp.Added = old.Copies[idx].Added
			} else {
				cp.Added = time.Now().Unix()
			}
		}
		g.Touched = time.Now().UnixMilli()
		*old = g
	}
	if c.Focus != nil {
		l.Focus = *c.Focus
	}
	if c.Pins != nil {
		l.Pins = *c.Pins
	}
	if c.Wish != nil {
		l.Wish = *c.Wish
	}
	if c.Lists != nil {
		l.Lists = *c.Lists
	}
	if c.Alias != nil {
		l.Alias = strings.TrimSpace(*c.Alias)
	}
	if c.Bio != nil {
		l.Bio = *c.Bio
	}
	if c.Visible != nil {
		l.Visible = *c.Visible
	}
	return l.Validate()
}
func (l *Library) RemoveCopy(id int, copyID string) error {
	g := l.Find(id)
	if g == nil {
		return ErrInvalid
	}
	i := slices.IndexFunc(g.Copies, func(c Copy) bool { return c.ID == copyID })
	if i < 0 {
		return ErrInvalid
	}
	g.Copies = slices.Delete(g.Copies, i, i+1)
	if g.Steam != nil && g.Steam.CopyID == copyID {
		g.Steam = nil
	}
	if len(g.Copies) == 0 {
		drop := func(v int) bool { return v == id }
		l.Pins = slices.DeleteFunc(l.Pins, drop)
		for j := range l.Lists {
			l.Lists[j].Games = slices.DeleteFunc(l.Lists[j].Games, drop)
		}
	}
	return nil
}
