package server

import (
	"context"
	"database/sql"
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/Ulzuhan/oneleft/internal/catalog"
	"github.com/Ulzuhan/oneleft/internal/library"
	"github.com/Ulzuhan/oneleft/internal/platform"
)

type inventoryQuery struct {
	Game   int    `json:"gameId,omitempty" jsonschema:"Omit for library preferences and lists"`
	List   string `json:"listId,omitempty" jsonschema:"Optional list to read in its saved order"`
	Offset int    `json:"offset,omitempty"`
	Limit  int    `json:"limit,omitempty"`
}

func (s *Server) inventoryDetails(ctx context.Context, c grant, q inventoryQuery) (m, error) {
	var out m
	e := s.transaction(ctx, func(tx *sql.Tx) error {
		rights, e := access(ctx, tx, c)
		if e != nil {
			return e
		}
		rec, e := load(ctx, tx, c.owner)
		if e != nil {
			return e
		}
		out = m{"version": rec.Version, "grants": rights}
		if q.Game == 0 {
			if q.List != "" {
				ids, ok := rec.Titles(q.List)
				if !ok {
					return errNotFound
				}
				x, y, e := page(q.Offset, q.Limit, len(ids))
				if e != nil {
					return e
				}
				out["ids"], out["total"], out["offset"] = ids[x:y], len(ids), q.Offset
				return nil
			}
			out["pins"], out["focus"], out["visibleBadges"] = rec.Pins, rec.Focus, rec.Visible
			if rights.Notes {
				out["alias"], out["bio"] = rec.Alias, rec.Bio
			}
			lists := []m{}
			for _, l := range rec.Lists {
				lists = append(lists, m{"id": l.ID, "label": l.Label, "count": len(l.Games)})
			}
			out["lists"] = lists
			return nil
		}
		g := rec.Find(q.Game)
		if g == nil {
			return errNotFound
		}
		out["game"] = safeGame(g, true)
		out["duration"], out["art"] = g.Duration, g.Art
		out["memberships"] = memberships(&rec.Library, g.ID)
		if rights.Notes {
			out["note"], out["review"], out["description"] = g.Note, g.Review, g.Description
		}
		copies := []m{}
		for _, cp := range g.Copies {
			v := m{"id": cp.ID, "system": cp.Sys, "kind": cp.Kind, "edition": cp.Edition}
			if rights.Money {
				v["priceEUR"] = cp.Price
			}
			if rights.Copies {
				v["details"], v["store"], v["date"], v["condition"] = cp.Details, cp.Store, cp.Date, cp.Condition
			}
			copies = append(copies, v)
		}
		out["copies"] = copies
		return nil
	})
	return out, e
}

type statsQuery struct {
	Year     int    `json:"year,omitempty" jsonschema:"Purchase year for monthly totals. Defaults to current UTC year."`
	System   string `json:"system,omitempty"`
	Spending bool   `json:"spending,omitempty" jsonschema:"Explicitly request totals in EUR cents if allowed"`
}

func (s *Server) libraryStats(ctx context.Context, c grant, q statsQuery) (m, error) {
	if q.Year == 0 {
		q.Year = time.Now().UTC().Year()
	}
	if q.Year < 1950 || q.Year > 2099 || q.System != "" && !platform.Known(q.System) {
		return nil, invalid
	}
	if q.Spending {
		access, e := access(ctx, s.db, c)
		if e != nil {
			return nil, e
		}
		if !access.Money {
			return nil, errForbidden
		}
	}
	rec, e := load(ctx, s.db, c.owner)
	if e != nil {
		return nil, e
	}
	history, e := readHistory(ctx, s.db, c.owner)
	if e != nil {
		return nil, e
	}
	months := [12]int{}
	statuses, systems, formats := map[string]int{}, map[string]int{}, map[string]int{}
	years := map[int]int{}
	titles, copies, rated, ratings, unknown, priced := 0, 0, 0, 0, 0, 0
	var spending int64
	hours := 0.
	for _, g := range rec.Games {
		platforms := map[string]bool{}
		for _, cp := range g.Copies {
			if q.System != "" && cp.Sys != q.System {
				continue
			}
			copies++
			platforms[cp.Sys] = true
			formats[cp.Kind]++
			if d, e := time.Parse(time.DateOnly, cp.Date); e == nil {
				years[d.Year()]++
				if d.Year() == q.Year {
					months[d.Month()-1]++
				}
			} else {
				unknown++
			}
			if q.Spending && cp.Price != "" {
				cost, _ := strconv.ParseFloat(cp.Price, 64)
				spending += int64(math.Round(100 * cost))
				priced++
			}
		}
		if len(platforms) == 0 {
			continue
		}
		for sys := range platforms {
			systems[sys]++
		}
		titles++
		statuses[g.State]++
		hours += g.Hrs
		if g.Rating > 0 {
			rated++
			ratings += g.Rating
		}
	}
	out := m{"titles": titles, "copies": copies, "formats": formats, "platforms": systems, "hours": hours, "statuses": statuses, "rated": rated, "months": months, "year": q.Year, "years": years, "undated": unknown, "history": history, "milestones": rec.Milestones, "goals": rec.Goals()}
	if rated > 0 {
		out["averageRating"] = float64(ratings) / float64(rated)
	}
	if q.Spending {
		out["priced"], out["totalCentsEUR"] = priced, spending
	}
	return out, nil
}

type copyPatch struct {
	ID        string  `json:"copyId"`
	Sys       *string `json:"system,omitempty"`
	Kind      *string `json:"kind,omitempty"`
	Store     *string `json:"store,omitempty"`
	Price     *string `json:"priceEUR,omitempty"`
	Date      *string `json:"purchaseDate,omitempty"`
	Edition   *string `json:"edition,omitempty"`
	Condition *string `json:"condition,omitempty"`
	Language  *string `json:"boxLanguage,omitempty"`
	Region    *string `json:"region,omitempty"`
	Medium    *string `json:"medium,omitempty"`
	Barcode   *string `json:"barcode,omitempty"`
	Seal      *string `json:"seal,omitempty"`
	Box       *string `json:"box,omitempty"`
	Manual    *string `json:"manual,omitempty"`
	Access    *string `json:"access,omitempty"`
}
type gamePatch struct {
	ID          int         `json:"gameId"`
	Title       *string     `json:"title,omitempty"`
	Studio      *string     `json:"studio,omitempty"`
	Genre       *string     `json:"genre,omitempty"`
	Year        *int        `json:"year,omitempty"`
	Duration    *int        `json:"duration,omitempty"`
	Description *string     `json:"description,omitempty"`
	Ref         *string     `json:"wikidata,omitempty"`
	Note        *string     `json:"note,omitempty"`
	Review      *string     `json:"review,omitempty"`
	State       *string     `json:"state,omitempty"`
	Favorite    *bool       `json:"favorite,omitempty"`
	Hours       *float64    `json:"hours,omitempty"`
	Rating      *int        `json:"rating,omitempty"`
	Platforms   []string    `json:"platforms,omitempty"`
	Copies      []copyPatch `json:"copies,omitempty"`
}

func (p gamePatch) patch(g *library.Game, rights assistAccess) error {
	if (p.Note != nil || p.Review != nil || p.Description != nil) && !rights.Notes || len(p.Copies) > 0 && !rights.Copies {
		return errForbidden
	}
	if p.Ref != nil && *p.Ref != g.Source {
		if g.Verified {
			return invalid
		}
		if *p.Ref != "" {
			entry, ok := catalog.ByRef(*p.Ref)
			if !ok {
				return invalid
			}
			for _, cp := range g.Copies {
				if !slices.Contains(entry.Platforms, cp.Sys) {
					return conflict
				}
			}
		}
		g.Source = *p.Ref
	}
	if len(p.Platforms) > 0 {
		g.Platforms = p.Platforms
	}
	setIf(&g.Name, p.Title)
	setIf(&g.Studio, p.Studio)
	setIf(&g.Genre, p.Genre)
	setIf(&g.Year, p.Year)
	setIf(&g.Duration, p.Duration)
	setIf(&g.Note, p.Note)
	setIf(&g.Review, p.Review)
	setIf(&g.Description, p.Description)
	setIf(&g.State, p.State)
	setIf(&g.Fav, p.Favorite)
	setIf(&g.Hrs, p.Hours)
	setIf(&g.Rating, p.Rating)
	seen := map[string]bool{}
	for _, v := range p.Copies {
		if v.Price != nil && !rights.Money {
			return errForbidden
		}
		idx := slices.IndexFunc(g.Copies, func(cp library.Copy) bool { return cp.ID == v.ID })
		if idx < 0 || seen[v.ID] {
			return invalid
		}
		seen[v.ID] = true
		cp := &g.Copies[idx]
		old := *cp
		setIf(&cp.Sys, v.Sys)
		setIf(&cp.Kind, v.Kind)
		setIf(&cp.Store, v.Store)
		setIf(&cp.Edition, v.Edition)
		setIf(&cp.Price, v.Price)
		setIf(&cp.Date, v.Date)
		setIf(&cp.Condition, v.Condition)
		setIf(&cp.Region, v.Region)
		setIf(&cp.Language, v.Language)
		setIf(&cp.Barcode, v.Barcode)
		setIf(&cp.Medium, v.Medium)
		setIf(&cp.Manual, v.Manual)
		setIf(&cp.Seal, v.Seal)
		setIf(&cp.Box, v.Box)
		setIf(&cp.Access, v.Access)
		if cp.Sys != "sw2" && library.EditionKey(cp.Edition) == "nintendo switch 2 edition" {
			return invalid
		}
		if old.Sys != cp.Sys || old.Kind != cp.Kind || old.Store != cp.Store || old.Edition != cp.Edition {
			if g.Steam != nil && g.Steam.CopyID == cp.ID {
				return conflict
			}
			for j, other := range g.Copies {
				if idx != j && duplicate(library.CopyMatch(*cp, other)) {
					return conflict
				}
			}
		}
	}
	return nil
}

type listPatch struct {
	ID       string `json:"listId,omitempty"`
	Label    string `json:"label,omitempty"`
	Games    *[]int `json:"games,omitempty" jsonschema:"Full ordered owned game IDs. An explicit empty array clears the list."`
	Position *int   `json:"position,omitempty" jsonschema:"Zero-based list position."`
}
type preferences struct {
	Alias   *string   `json:"alias,omitempty"`
	Bio     *string   `json:"bio,omitempty"`
	Focus   *string   `json:"focus,omitempty"`
	Pins    *[]int    `json:"pins,omitempty"`
	Visible *[]string `json:"visibleBadges,omitempty"`
}
type libraryIntent struct {
	Key         string       `json:"requestId"`
	Op          string       `json:"operation" jsonschema:"edit (up to 50 games), list (create, reorder, rename or replace), deleteList, preferences, move, merge, undo, refreshShare or share"`
	Games       []gamePatch  `json:"games,omitempty"`
	List        *listPatch   `json:"list,omitempty"`
	Preferences *preferences `json:"preferences,omitempty"`
	From        int          `json:"from,omitempty"`
	To          int          `json:"to,omitempty" jsonschema:"Target game ID. For move, omit and specify title to split into a new game."`
	CopyID      string       `json:"copyId,omitempty"`
	Title       string       `json:"title,omitempty"`
	Progress    int          `json:"progressFrom,omitempty" jsonschema:"When both games have progress, select which game ID to keep."`
	Same        bool         `json:"includeDuplicates,omitempty"`
	History     string       `json:"historyId,omitempty"`
	Share       string       `json:"shareRef,omitempty"`
	IDs         []int        `json:"ids,omitempty"`
	Reviews     bool         `json:"reviews,omitempty"`
	Scope       string       `json:"scope,omitempty" jsonschema:"For a new classic selection. profile, wish, favorites, list ID or sys-PLATFORM."`
	Audience    string       `json:"audience,omitempty" jsonschema:"Classic share only. link or public. Manage individual invitations on the website."`
}

func (s *Server) proposeLibraryEdit(ctx context.Context, c grant, q libraryIntent) (m, error) {
	return s.prepare(ctx, c, "library", q.Key, q)
}

func (a *task) edit() error {
	var q libraryIntent
	if json.Unmarshal(a.data, &q) != nil || len(q.Games) > 50 || (len(q.Games) > 0) != (q.Op == "edit") || (q.Preferences != nil) != (q.Op == "preferences") || (q.List != nil) != among(q.Op, "list", "deleteList") {
		return invalid
	}
	owner := a.client.owner
	rec := &a.rec
	a.preview["operation"] = q.Op
	a.summary["operation"] = q.Op
	change := library.Change{Version: rec.Version}
	switch q.Op {
	case "edit":
		before := []library.Game{}
		names := []string{}
		targets := map[int][]string{}
		for _, p := range q.Games {
			g := rec.Find(p.ID)
			if g == nil || len(g.Copies) == 0 {
				return errNotFound
			}
			next := *g
			next.Copies = slices.Clone(g.Copies)
			if e := p.patch(&next, a.rights); e != nil {
				return e
			}
			if string(encoded(next)) == string(encoded(g)) {
				return conflict
			}
			before = append(before, *g)
			change.Games = append(change.Games, next)
			names = append(names, g.Name)
			targets[g.ID] = nil
		}
		if e := rec.Apply(change); e != nil {
			return e
		}
		a.preview["beforeGames"], a.preview["afterGames"] = before, change.Games
		a.summary["titles"] = names
		if !a.apply {
			return nil
		}
		id, e := rememberChanges(a.ctx, a.tx, owner, "metadata", rec, targets)
		if e != nil {
			return e
		}
		a.summary["undo"] = id
	case "preferences":
		p := q.Preferences
		if (p.Alias != nil || p.Bio != nil) && !a.rights.Notes {
			return errForbidden
		}
		show := func() m {
			return m{"alias": rec.Alias, "bio": rec.Bio, "pins": rec.Pins, "focus": rec.Focus, "visibleBadges": slices.Clone(rec.Visible)}
		}
		a.preview["before"] = show()
		change.Alias, change.Bio, change.Focus, change.Pins, change.Visible = p.Alias, p.Bio, p.Focus, p.Pins, p.Visible
		if e := rec.Apply(change); e != nil {
			return e
		}
		a.preview["after"] = show()
	case "list", "deleteList":
		p := q.List
		lists := slices.Clone(rec.Lists)
		pos := slices.IndexFunc(lists, func(l library.List) bool { return l.ID == p.ID })
		if p.ID != "" && pos < 0 {
			return errNotFound
		}
		v := library.List{ID: randID(), Games: []int{}}
		if pos >= 0 {
			v = lists[pos]
			a.preview["before"] = m{"label": v.Label, "games": v.Games, "position": pos}
			lists = slices.Delete(lists, pos, pos+1)
		} else {
			pos = len(lists)
		}
		if q.Op == "deleteList" {
			if p.ID == "" || p.Label != "" || p.Games != nil || p.Position != nil {
				return invalid
			}
			links, e := readLinks(a.ctx, a.tx, owner)
			if e != nil {
				return e
			}
			affected := []m{}
			for _, l := range links {
				if l.Scope == p.ID {
					affected = append(affected, m{"label": l.Label, "audience": l.Audience})
					a.bind(l.Reference)
				}
			}
			a.preview["withdraws"] = affected
			if a.apply {
				if _, e = a.tx.Exec("DELETE FROM shares WHERE owner=? AND scope=?", owner, p.ID); e != nil {
					return e
				}
			}
		} else {
			if p.Label != "" {
				v.Label = p.Label
			}
			if p.Games != nil {
				v.Games = *p.Games
			}
			if p.Position != nil {
				pos = *p.Position
			}
			if pos < 0 || pos > len(lists) {
				return invalid
			}
			lists = slices.Insert(lists, pos, v)
			a.preview["after"] = m{"label": v.Label, "games": v.Games, "position": pos}
			if a.apply {
				a.summary["listId"] = v.ID
			}
		}
		change.Lists = &lists
		if e := rec.Apply(change); e != nil {
			return e
		}
	case "merge", "move":
		from := rec.Find(q.From)
		if from == nil {
			return errNotFound
		}
		before := []*library.Game{from}
		target := q.To
		if to := rec.Find(target); to != nil {
			before = append(before, to)
		}
		if q.Op == "merge" {
			var duplicate, progress bool
			var merged library.Game
			in := mergeInput{From: q.From, To: q.To, Version: rec.Version, ConfirmSame: q.Same, Progress: q.Progress}
			if e := mergeGames(a.ctx, a.tx, owner, in, &duplicate, &progress, &merged); e != nil {
				return e
			}
			a.preview["duplicate"], a.preview["progress"] = duplicate, progress
		} else {
			if to := rec.Find(q.To); to != nil {
				for _, cp := range from.Copies {
					if cp.ID == q.CopyID && duplicate(to.CheckCopy(cp)) {
						if !q.Same {
							return conflict
						}
						a.preview["duplicate"] = true
					}
				}
			}
			if e := moveGame(a.ctx, a.tx, owner, rec.Version, q.From, q.CopyID, q.To, q.Title, &target); e != nil {
				return e
			}
		}
		after, e := load(a.ctx, a.tx, owner)
		if e != nil {
			return e
		}
		next := []*library.Game{}
		for _, id := range []int{q.From, target} {
			if v := after.Find(id); v != nil {
				next = append(next, v)
			}
		}
		a.preview["beforeGames"], a.preview["afterGames"] = before, next
		a.summary["target"] = target
		return nil
	case "undo":
		var kind string
		if e := a.tx.QueryRow("SELECT kind FROM review_history WHERE id=? AND owner=? AND expires>?", q.History, owner, now()).Scan(&kind); e != nil {
			return e
		}
		affected, skipped := []string{}, []string{}
		if e := undoHistory(a.ctx, a.tx, owner, q.History, rec.Version, false, &affected, &skipped); e != nil {
			return e
		}
		a.preview["affected"], a.preview["skipped"], a.preview["historyKind"] = affected, skipped, kind
		a.summary["affected"], a.summary["skipped"] = len(affected), len(skipped)
		return nil
	case "refreshShare", "share":
		if q.Reviews && !a.rights.Notes {
			return errForbidden
		}
		if q.Op == "share" {
			if !among(q.Audience, "link", "public") {
				return invalid
			}
			in := shareInput{Scope: q.Scope, Audience: q.Audience, Reviews: q.Reviews, IDs: q.IDs, Version: rec.Version}
			art, e := artworkFor(a.tx, owner, in.Audience)
			if e != nil {
				return e
			}
			selection, e := project(&rec.Library, in, art)
			if e != nil {
				return e
			}
			a.preview["classic"] = selection
			a.bind(selection)
			v, e := insertSnapshot(a.tx, owner, selection, in)
			if e != nil {
				return e
			}
			if a.apply {
				a.summary["shareRef"] = v.Reference
			}
			a.summary["titles"] = len(selection.Cards)
			return nil
		}
		links, e := readLinks(a.ctx, a.tx, owner)
		if e != nil {
			return e
		}
		for _, l := range links {
			if l.Reference != q.Share {
				continue
			}
			var result m
			if e = refreshSnapshot(a.ctx, a.tx, owner, l.ID, rec.Version, q.IDs, q.Reviews, "", &result); e != nil {
				return e
			}
			proof := result["revision"].(string)
			a.bind(proof)
			a.preview["classic"], a.preview["oldClassic"] = result["after"], result["before"]
			if a.apply {
				return refreshSnapshot(a.ctx, a.tx, owner, l.ID, rec.Version, q.IDs, q.Reviews, proof, &result)
			}
			return nil
		}
		return errNotFound
	default:
		return invalid
	}
	if !a.apply {
		return nil
	}
	return rec.persist(a.tx, owner)
}
