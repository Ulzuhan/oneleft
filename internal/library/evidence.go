package library

import (
	_ "embed"
	"encoding/json"
	"slices"
)

// Source IDs connect a player-owned record to a release without replacing its
// local ID. Lists, pins, Steam links and outstanding proposals keep that ID.
type Reference struct {
	Update   string `json:"update,omitempty"`
	ID       int    `json:"id"`
	Native   string `json:"native"`
	Format   string `json:"format"`
	Reviewed string `json:"reviewed"`
	Source   string `json:"source"`
}

//go:embed evidence.json
var evidence []byte

var references = func() map[string]Reference {
	var refs map[string]Reference
	if e := json.Unmarshal(evidence, &refs); e != nil {
		panic(e)
	}
	return refs
}()

func (g *Game) Reference() (Reference, bool) {
	ref, ok := references[g.Source]
	return ref, ok
}

func (g *Game) release() (Game, bool) {
	if item, ok := canonical[g.ID]; ok {
		return item, true
	}
	if ref, ok := references[g.Source]; ok && ref.ID > 10044 {
		item, ok := canonical[ref.ID]
		return item, ok
	}
	return Game{}, false
}

// A boxed download counts toward the all-format selection. A game-key card is
// a physical copy. A subscription is tracked separately from ownership.
func (g *Game) Collected(sys string, physical bool) bool {
	for _, c := range g.Copies {
		if c.Sys == sys && c.Access != "subscription" && (!physical || c.Kind == "physical" && c.Medium != "code") {
			return true
		}
	}
	return false
}

// An upgrade can enlarge a completed set. Date-less records are labeled as
// previous completions, never backdated to a purchase or migration day.
func (l *Library) PreviousGoals() {
	prior := *l
	prior.Games = slices.DeleteFunc(slices.Clone(l.Games), func(g Game) bool {
		ref, ok := g.Reference()
		return ok && ref.ID > 10044
	})
	for _, b := range prior.Goals() {
		if !b.Earned() {
			continue
		}
		if l.Milestones == nil {
			l.Milestones = map[string]Milestone{}
		}
		if _, ok := l.Milestones[b.Key]; !ok {
			l.Milestones[b.Key] = Milestone{Selection: "2026.12-2", Target: b.Max, Previous: true}
		}
	}
}

// V1 collections can have completed the previous challenge without storing
// a milestone, for example on a read-only upgrade. Run before Catalog adds new
// releases. Never reconstruct a previous achievement for a smaller sample.
func (l *Library) PreserveSwitchGoals() {
	l.preserveSelection(10073, "2026.12-3", map[string]int{"sw-all": 22, "sw-disc": 21})
}

func (l *Library) PreserveV2Goals() {
	l.preserveSelection(10114, "2026.12-4", map[string]int{"sw-all": 63, "sw-disc": 60, "sw2-all": 10, "sw2-disc": 8})
}

func (l *Library) preserveSelection(lastID int, release string, targets map[string]int) {
	prior := *l
	prior.Games = slices.DeleteFunc(slices.Clone(l.Games), func(g Game) bool {
		ref, ok := g.Reference()
		return ok && ref.ID > lastID
	})
	for _, b := range prior.Goals() {
		if !b.Earned() || targets[b.Key] != b.Max {
			continue
		}
		if l.Milestones == nil {
			l.Milestones = map[string]Milestone{}
		}
		if _, seen := l.Milestones[b.Key]; !seen {
			l.Milestones[b.Key] = Milestone{Previous: true, Selection: release, Target: b.Max}
		}
	}
}
