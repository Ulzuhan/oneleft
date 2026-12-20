// Package steam handles an explicit local import, never account ownership proof.
package steam

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Ulzuhan/oneleft/internal/catalog"
	"github.com/Ulzuhan/oneleft/internal/library"
)

type Item struct {
	AppID    int64  `json:"appid"`
	Name     string `json:"name"`
	Playtime *int   `json:"playtime_forever,omitempty"`
}
type Candidate struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}
type Row struct {
	Source string `json:"wikidata,omitempty"`
	Item
	Match   string      `json:"match"`
	Target  int         `json:"target"`
	Choices []Candidate `json:"choices,omitempty"`
}
type Preview struct {
	Rows     []Row `json:"rows"`
	Repeated int   `json:"repeated"`
}
type Selection struct {
	AppID  int64 `json:"appid"`
	Target int   `json:"target"`
}
type Result struct {
	Added   int `json:"added"`
	Matched int `json:"matched"`
	Updated int `json:"updated"`
}

func digital(c library.Copy) bool {
	return c.Sys == "pc" && c.Kind == "digital" && strings.EqualFold(strings.TrimSpace(c.Store), "Steam")
}
func Plan(l *library.Library, items []Item) (Preview, error) {
	p := Preview{Rows: []Row{}}
	if len(items) == 0 || len(items) > 20000 {
		return p, library.ErrInvalid
	}
	byName := map[string][]Candidate{}
	bySource := map[string]Candidate{}
	byApp := map[int64]*library.Game{}
	for i := range l.Games {
		g := &l.Games[i]
		if g.Steam != nil {
			byApp[g.Steam.AppID] = g
			continue
		}
		if g.Verified && !slices.Contains(g.Platforms, "pc") {
			continue
		}
		if g.Source != "" {
			bySource[g.Source] = Candidate{g.ID, g.Name}
		}
		key := library.Normalize(g.Name)
		if key != "" && len(byName[key]) < 25 {
			byName[key] = append(byName[key], Candidate{g.ID, g.Name})
		}
	}
	seen := map[int64]int{}
	duplicates := map[string]bool{}
	for _, item := range items {
		item.Name = strings.TrimSpace(item.Name)
		if item.AppID < 1 || item.AppID > 4294967295 || !library.Title(item.Name, 240) || item.Playtime != nil && (*item.Playtime < 0 || *item.Playtime > 60_000_000) {
			return p, library.ErrInvalid
		}
		if j, ok := seen[item.AppID]; ok {
			prev := &p.Rows[j]
			if prev.Name != item.Name {
				return p, library.ErrConflict
			}
			if item.Playtime != nil && (prev.Playtime == nil || *prev.Playtime < *item.Playtime) {
				prev.Playtime = item.Playtime
			}
			p.Repeated++
			continue
		}
		seen[item.AppID] = len(p.Rows)
		p.Rows = append(p.Rows, Row{Item: item, Match: "new"})
	}
	for i := range p.Rows {
		row := &p.Rows[i]
		if g, ok := byApp[row.AppID]; ok {
			row.Match = "same"
			row.Target = g.ID
			if row.Playtime != nil && *row.Playtime != g.Steam.Minutes {
				row.Match = "minutes"
			}
			continue
		}
		key := library.Normalize(row.Name)
		candidates := byName[key]
		if entry, ok := catalog.MatchSteam(row.AppID, row.Name); ok {
			row.Source = entry.Ref
			if x, ok := bySource[entry.Ref]; ok {
				candidates = []Candidate{x}
			}
		}
		if len(candidates) > 0 {
			row.Choices = candidates
			row.Match = "link"
			if len(candidates) == 1 && !duplicates[key] {
				row.Target = candidates[0].ID
			} else {
				row.Match = "choose"
			}
		}
		duplicates[key] = true
	}
	return p, nil
}
func Apply(l *library.Library, p Preview, selected []Selection) (Result, error) {
	result := Result{}
	if len(selected) == 0 || len(selected) > len(p.Rows) {
		return result, library.ErrInvalid
	}
	byApp := map[int64]Row{}
	for _, row := range p.Rows {
		byApp[row.AppID] = row
	}
	gameByID := map[int]int{}
	linked := map[string]bool{}
	for i := range l.Games {
		gameByID[l.Games[i].ID] = i
		linked[l.Games[i].Source] = true
	}
	next := l.Next()
	for _, choice := range selected {
		row, ok := byApp[choice.AppID]
		if !ok || row.Match == "same" {
			return result, library.ErrInvalid
		}
		delete(byApp, choice.AppID)
		idx, exists := gameByID[choice.Target]
		if row.Match == "minutes" {
			if !exists || choice.Target != row.Target || row.Playtime == nil {
				return result, library.ErrInvalid
			}
			g := &l.Games[idx]
			if g.Steam == nil || g.Steam.AppID != choice.AppID {
				return result, library.ErrConflict
			}
			g.Steam.Minutes = *row.Playtime
			result.Updated++
			continue
		}
		minutes := 0
		if row.Playtime != nil {
			minutes = *row.Playtime
		}
		if choice.Target == 0 {
			idx = len(l.Games)
			game := library.Game{ID: next, Name: row.Name, Art: int(row.AppID%31) + 1, State: "pending", Platforms: []string{"pc"}, Genre: "unknown", Copies: []library.Copy{}}
			if row.Source != "" && !linked[row.Source] {
				if entry, ok := catalog.ByRef(row.Source); ok {
					game = library.FromSource(entry, next)
					game.Name = row.Name
					linked[row.Source] = true
				}
			}
			l.Games = append(l.Games, game)
			next++
			result.Added++
		} else {
			if !exists || !slices.ContainsFunc(row.Choices, func(c Candidate) bool { return c.ID == choice.Target }) {
				return result, library.ErrInvalid
			}
			if l.Games[idx].Steam != nil {
				return result, library.ErrConflict
			}
			result.Matched++
		}
		g := &l.Games[idx]
		if len(g.Copies) == 0 && g.Hrs == 0 && g.State == "pending" && g.Note == "" && g.Rating == 0 {
			g.Hrs = math.Round(float64(minutes)/6) / 10
		}
		if !slices.Contains(g.Platforms, "pc") {
			if g.Verified {
				return result, library.ErrInvalid
			}
			g.Platforms = append(g.Platforms, "pc")
		}
		i := slices.IndexFunc(g.Copies, digital)
		if i < 0 {
			i = len(g.Copies)
			g.Copies = append(g.Copies, library.Copy{ID: "steam-" + strconv.FormatInt(row.AppID, 10), Sys: "pc", Kind: "digital", Store: "Steam", Details: library.Details{Added: time.Now().Unix()}})
		}
		g.Copies[i].Store = "Steam"
		g.Steam = &library.Steam{AppID: row.AppID, Minutes: minutes, CopyID: g.Copies[i].ID}
		g.Touched = time.Now().UnixMilli()
	}
	l.Wish = slices.DeleteFunc(l.Wish, func(id int) bool { i, ok := gameByID[id]; return ok && len(l.Games[i].Copies) > 0 })
	return result, l.Validate()
}
