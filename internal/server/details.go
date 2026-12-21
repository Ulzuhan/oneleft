package server

import (
	"encoding/json"
	"github.com/Ulzuhan/oneleft/internal/library"
	"strconv"
)

type extraCopy struct {
	library.Details
	Unknown bool `json:"unknown,omitempty"`
}
type extras struct {
	Selection  string                       `json:"selection,omitempty"`
	Chosen     map[int]bool                 `json:"chosen,omitempty"`
	Copies     map[string]extraCopy         `json:"copies,omitempty"`
	Focus      string                       `json:"focus,omitempty"`
	Milestones map[string]library.Milestone `json:"milestones,omitempty"`
}

func detailKey(game int, copy string) string { return strconv.Itoa(game) + "/" + copy }
func (rec *record) restoreDetails(raw []byte) error {
	if len(raw) == 0 {
		return nil
	}
	var saved extras
	if e := json.Unmarshal(raw, &saved); e != nil {
		return e
	}
	rec.Focus = saved.Focus
	rec.Milestones = saved.Milestones
	for i := range rec.Games {
		g := &rec.Games[i]
		if saved.Chosen[g.ID] {
			g.ArtChosen = true
		}
		for j := range g.Copies {
			c := &g.Copies[j]
			if v, ok := saved.Copies[detailKey(g.ID, c.ID)]; ok {
				c.Details = v.Details
				if v.Unknown && c.Condition == "good" {
					c.Condition = ""
				}
			}
		}
	}
	switch saved.Selection {
	case "":
		rec.PreserveSwitchGoals()
	case "2026.12-4":
		rec.PreserveV2Goals()
	case "2026.12-5":
		rec.PreserveV21Goals()
	}
	return nil
}

// v0.2.0 requires one of four conditions, even on digital copies. Only the
// compatibility document gets a placeholder. v1 presents the unknown value.
func (rec *record) compatible() ([]byte, []byte) {
	legacy := rec.Library
	ext := extras{Selection: library.Release, Focus: rec.Focus, Milestones: rec.Milestones, Copies: make(map[string]extraCopy)}
	legacy.Focus = ""
	legacy.Milestones = nil
	legacy.Games = append([]library.Game(nil), rec.Games...)
	for i := range legacy.Games {
		g := &legacy.Games[i]
		if g.ArtChosen {
			if ext.Chosen == nil {
				ext.Chosen = map[int]bool{}
			}
			ext.Chosen[g.ID] = true
			g.ArtChosen = false
		}
		cloned := false
		for j, c := range g.Copies {
			if c.Condition != "" && c.Details == (library.Details{}) {
				continue
			}
			if !cloned {
				g.Copies = append([]library.Copy(nil), g.Copies...)
				cloned = true
			}
			ext.Copies[detailKey(g.ID, c.ID)] = extraCopy{Details: c.Details, Unknown: c.Condition == ""}
			g.Copies[j].Details = library.Details{}
			if c.Condition == "" {
				g.Copies[j].Condition = "good"
			}
		}
	}
	return encoded(legacy), encoded(ext)
}
func (rec *record) recordMilestones() {
	for _, b := range rec.Goals() {
		if _, seen := rec.Milestones[b.Key]; b.Earned() && !seen {
			if rec.Milestones == nil {
				rec.Milestones = make(map[string]library.Milestone)
			}
			rec.Milestones[b.Key] = library.Milestone{At: now(), Selection: library.Release, Target: b.Max}
		}
	}
}
