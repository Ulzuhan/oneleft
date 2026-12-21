package server

import (
	"context"
	"slices"
	"strings"

	"github.com/Ulzuhan/oneleft/internal/catalog"
	"github.com/Ulzuhan/oneleft/internal/library"
	"github.com/Ulzuhan/oneleft/internal/platform"
)

type platformQuery struct {
	Query string `json:"query,omitempty" jsonschema:"Name, family, alias or code, e.g. Nintendo, NS2, PSX or Genesis. Omit for all."`
}

func (s *Server) platforms(_ context.Context, _ grant, in platformQuery) (m, error) {
	if !library.Bounded(in.Query, 80) {
		return nil, invalid
	}
	rows := platform.Search(in.Query)
	return m{"platforms": rows, "total": len(rows)}, nil
}

type copyInput struct {
	GameID  int    `json:"gameId,omitempty" jsonschema:"Existing game ID. Supply exactly one of gameId, wikidata or title."`
	Source  string `json:"wikidata,omitempty" jsonschema:"A Wikidata ID returned by library_search set=discover."`
	Title   string `json:"title,omitempty" jsonschema:"Use a title only if no identifier is known."`
	System  string `json:"system" jsonschema:"ID from platform_search. Nintendo Switch 2 = sw2, Switch = sw."`
	Kind    string `json:"kind" jsonschema:"physical or digital"`
	Medium  string `json:"medium,omitempty" jsonschema:"For a physical copy only, use code for a boxed download, other for accessories, or the known cartridge, keyCard or disc."`
	Edition string `json:"edition,omitempty" jsonschema:"Edition printed on this copy, if known. Keep it separate from the title."`
	Store   string `json:"store,omitempty" jsonschema:"Optional digital storefront for license comparison."`
}

func (a action) copy() library.Copy {
	return library.Copy{Kind: a.Kind, Sys: a.System, Store: a.Store, Edition: a.Edition}
}
func duplicate(result string) bool { return result == "duplicate" || result == "possible_duplicate" }

// identifyCopy is shared by the read-only preflight and proposal creation.
// Exact identifiers can safely be reused. A name alone cannot merge records.
func identifyCopy(l *library.Library, a *action) (string, []int, error) {
	if !platform.Known(a.System) || (a.Kind != "physical" && a.Kind != "digital") || !library.Bounded(a.Edition, 100) || !library.Bounded(a.Store, 80) {
		return "", nil, invalid
	}
	var g *library.Game
	switch {
	case a.GameID != 0:
		if a.Source != "" || a.Title != "" {
			return "", nil, invalid
		}
		g = l.Find(a.GameID)
		if g == nil {
			return "", nil, errNotFound
		}
	case a.Source != "":
		if a.Title != "" {
			return "", nil, invalid
		}
		g = l.FindSource(a.Source)
		if g == nil {
			entry, ok := catalog.ByRef(a.Source)
			if !ok {
				return "", nil, invalid
			}
			if !slices.Contains(entry.Platforms, a.System) {
				return "platform_mismatch", nil, nil
			}
		}
	case library.Title(a.Title, 200):
		base, edition := catalog.SplitTitle(a.Title)
		if edition != "" {
			if a.System != "sw2" {
				return "platform_mismatch", nil, nil
			}
			if a.Edition == "" {
				a.Edition = edition
			}
			a.Title = base
		}
	default:
		return "", nil, invalid
	}
	// A Switch 2 Edition package must never become a Switch copy by fallback.
	if a.System != "sw2" && library.EditionKey(a.Edition) == "nintendo switch 2 edition" {
		return "platform_mismatch", nil, nil
	}
	if g == nil {
		if ids := l.Candidates(a.Source, a.Title); len(ids) > 0 {
			return "review_title", ids, nil
		}
		return "new_title", nil, nil
	}
	a.GameID, a.Source = g.ID, ""
	if (g.Verified || g.Source != "") && !slices.Contains(g.Platforms, a.System) {
		return "platform_mismatch", nil, nil
	}
	if a.Kind == "physical" && !g.CanRecordPhysical(a.Medium) {
		return "format_mismatch", nil, nil
	}
	return g.CheckCopy(a.copy()), nil, nil
}

func (s *Server) checkCopy(ctx context.Context, c grant, q copyInput) (m, error) {
	sys, ok := platform.Resolve(q.System)
	if !ok || q.Medium != "" && (q.Kind != "physical" || !among(q.Medium, "disc", "cartridge", "keyCard", "code", "other")) {
		return nil, invalid
	}
	rec, e := load(ctx, s.db, c.owner)
	if e != nil {
		return nil, e
	}
	a := action{Op: "add_copy", Title: q.Title, GameID: q.GameID, Source: q.Source, System: sys, Kind: q.Kind, Store: q.Store, Edition: q.Edition, Medium: q.Medium}
	status, candidates, e := identifyCopy(&rec.Library, &a)
	if e != nil {
		return nil, e
	}
	out := m{"status": status, "system": sys, "kind": q.Kind, "edition": a.Edition, "duplicate": duplicate(status)}
	if a.GameID != 0 {
		g := rec.Find(a.GameID)
		out["gameId"] = g.ID
		out["title"] = g.Name
		if m := g.BoxMedium(); m != "" {
			out["boxMedium"] = m
		}
		out["platforms"] = g.Platforms
		out["copies"] = safeGame(g, true)["copies"]
	} else if a.Source != "" {
		entry, _ := catalog.ByRef(a.Source)
		out["wikidata"] = entry.Ref
		out["title"] = entry.Name
		out["platforms"] = entry.Platforms
	} else {
		out["title"] = strings.TrimSpace(a.Title)
	}
	if len(candidates) > 0 {
		options := []m{}
		for _, id := range candidates[:min(len(candidates), 10)] {
			g := rec.Find(id)
			options = append(options, m{"gameId": id, "title": g.Name, "year": g.Year, "platforms": g.Platforms, "match": g.CheckCopy(a.copy())})
		}
		out["candidates"] = options
		out["total"] = len(candidates)
	}
	return out, nil
}
