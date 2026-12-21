package server

import (
	"context"
	"database/sql"
	"github.com/Ulzuhan/oneleft/internal/library"
	"net/http"
	"slices"
	"time"
)

type mergeInput struct {
	Version     int  `json:"version"`
	From        int  `json:"from"`
	To          int  `json:"to"`
	Progress    int  `json:"progress"`
	ConfirmSame bool `json:"confirmSame"`
	Preview     bool `json:"preview"`
}

func (s *Server) merge(w http.ResponseWriter, r *http.Request, u user) error {
	var in mergeInput
	if parse(r, &in) != nil || in.From == in.To {
		return invalid
	}
	ctx := r.Context()
	var duplicates, progress bool
	var merged library.Game
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		return mergeGames(ctx, tx, u.owner, in, &duplicates, &progress, &merged)
	})
	if err != nil {
		return err
	}
	respond(w, 200, m{"duplicate": duplicates, "progress": progress, "game": merged})
	return nil
}

func mergeGames(ctx context.Context, tx *sql.Tx, owner string, in mergeInput, duplicateFound, progressFound *bool, result *library.Game) error {
	if in.From == in.To {
		return invalid
	}
	var progress, duplicates bool
	rec, e := load(ctx, tx, owner)
	if e != nil {
		return e
	}
	if rec.Version != in.Version {
		return conflict
	}
	src, dst := rec.Find(in.From), rec.Find(in.To)
	if src == nil || dst == nil || src.Verified || len(src.Copies) == 0 || len(dst.Copies) == 0 {
		return invalid
	}
	if src.Steam != nil && dst.Steam != nil || src.Source != "" && dst.Source != "" && src.Source != dst.Source || src.Cover != "" && dst.Cover != "" && src.Cover != dst.Cover {
		return conflict
	}
	hasProgress := func(g *library.Game) bool { return g.State != "pending" || g.Hrs != 0 || g.Rating != 0 }
	progress = hasProgress(src) && hasProgress(dst) && (src.State != dst.State || src.Hrs != dst.Hrs || src.Rating != dst.Rating)
	if progress && !in.Preview && in.Progress != in.From && in.Progress != in.To {
		return conflict
	}
	if !hasProgress(dst) || progress && in.Progress == src.ID {
		dst.Hrs = src.Hrs
		dst.Rating = src.Rating
		dst.State = src.State
	}
	if dst.Cover == "" {
		dst.Cover = src.Cover
	}
	if dst.Source == "" {
		dst.Source = src.Source
	}
	if dst.Steam == nil {
		dst.Steam = src.Steam
	}
	if dst.Duration == 0 {
		dst.Duration = src.Duration
	}
	if !dst.Verified {
		if dst.Year == 0 {
			dst.Year = src.Year
		}
		if dst.Studio == "" {
			dst.Studio = src.Studio
		}
		if dst.Genre == "unknown" {
			dst.Genre = src.Genre
		}
		for _, sys := range src.Platforms {
			if !slices.Contains(dst.Platforms, sys) {
				dst.Platforms = append(dst.Platforms, sys)
			}
		}
	}
	dst.Fav = dst.Fav || src.Fav
	combine := func(a, b string) string {
		if a == "" {
			return b
		}
		if b == "" || a == b {
			return a
		}
		return a + "\n\n" + b
	}
	dst.Note = combine(dst.Note, src.Note)
	dst.Review = combine(dst.Review, src.Review)
	dst.Description = combine(dst.Description, src.Description)
	if !library.Bounded(dst.Note, 1000) || !library.Bounded(dst.Review, 210) || !library.Bounded(dst.Description, 800) {
		return conflict
	}
	for _, c := range src.Copies {
		if !slices.Contains(dst.Platforms, c.Sys) || dst.Verified && !dst.Physical && c.Kind == "physical" {
			return conflict
		}
		if slices.ContainsFunc(dst.Copies, func(v library.Copy) bool { return c.ID == v.ID }) {
			return conflict
		}
		if duplicate(dst.CheckCopy(c)) {
			duplicates = true
		}
		dst.Copies = append(dst.Copies, c)
	}
	if duplicates && !in.Preview && !in.ConfirmSame {
		return conflict
	}
	relink := func(ids []int) []int {
		j := slices.Index(ids, in.From)
		if j < 0 {
			return ids
		}
		if slices.Contains(ids, in.To) {
			return slices.Delete(ids, j, j+1)
		}
		ids[j] = in.To
		return ids
	}
	rec.Pins = relink(rec.Pins)
	for i := range rec.Lists {
		rec.Lists[i].Games = relink(rec.Lists[i].Games)
	}
	dst.Touched = time.Now().UnixMilli()
	*result, *duplicateFound, *progressFound = *dst, duplicates, progress
	rec.Games = slices.DeleteFunc(rec.Games, func(g library.Game) bool { return g.ID == in.From })
	rec.Catalog()
	if e = rec.Validate(); e != nil {
		return e
	}
	if in.Preview {
		return nil
	}
	if _, e = rememberChanges(ctx, tx, owner, "merge", &rec, map[int][]string{in.From: nil, in.To: nil}); e != nil {
		return e
	}
	if e = updatePhotos(tx, owner, &rec.Library, nil); e != nil {
		return e
	}
	return rec.persist(tx, owner)
}
