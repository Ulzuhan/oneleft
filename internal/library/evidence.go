package library

import (
	_ "embed"
	"encoding/json"
	"slices"
)

// Source IDs connect a player-owned record to a release without replacing its
// local ID. Lists, pins, Steam links and outstanding proposals keep that ID.
type Reference struct {
	Secondary  string `json:"secondary,omitempty"`
	Region     string `json:"region,omitempty"`
	SharedCard string `json:"sharedCard,omitempty"`
	BoxedCode  bool   `json:"boxedCode,omitempty"`
	Accessory  bool   `json:"accessory,omitempty"`
	Update     string `json:"update,omitempty"`
	ID         int    `json:"id"`
	Native     string `json:"native"`
	Format     string `json:"format"`
	Reviewed   string `json:"reviewed"`
	Source     string `json:"source"`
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

// A download can still have a retail box or a hardware kit. Preserve the box
// and its photo without creating a cartridge for the physical challenge.
func (g *Game) BoxMedium() string {
	if g.Verified && !g.Physical {
		ref, _ := g.Reference()
		if ref.BoxedCode {
			return "code"
		}
		if ref.Accessory {
			return "other"
		}
	}
	return ""
}
func (g *Game) CanRecordPhysical(medium string) bool {
	return !g.Verified || g.Physical || medium != "" && g.BoxMedium() == medium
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
var earlierSelections = map[string]map[string]int{
	"2026.12-3": {"sw-all": 22, "sw-disc": 21},
	"2026.12-4": {"sw-all": 63, "sw-disc": 60, "sw2-all": 10, "sw2-disc": 8},
	"2026.12-5": {"sw-all": 105, "sw-disc": 97, "sw2-all": 25, "sw2-disc": 19},
}

func (l *Library) PreserveSwitchGoals() { l.preserveSelection(10073, "2026.12-3") }
func (l *Library) PreserveV2Goals()     { l.preserveSelection(10114, "2026.12-4") }
func (l *Library) PreserveV21Goals()    { l.preserveSelection(10171, "2026.12-5") }

// Imports must be able to read the same undated milestones an upgrade can create.
func (m Milestone) Undated(key string) bool {
	return m.Previous && m.At == 0 && m.Target > 0 && (m.Selection == "2026.12-2" || earlierSelections[m.Selection][key] == m.Target)
}

func (l *Library) preserveSelection(lastID int, release string) {
	targets := earlierSelections[release]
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
