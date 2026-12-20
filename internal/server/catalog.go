package server

import (
	"net/http"
	"slices"
	"unicode/utf8"

	"github.com/Ulzuhan/oneleft/internal/catalog"
	"github.com/Ulzuhan/oneleft/internal/library"
)

type catalogQuery struct {
	Query  string `json:"query"`
	System string `json:"system"`
	Offset int    `json:"offset"`
	Limit  int    `json:"limit"`
}

func lookup(q catalogQuery, collection *library.Library) (m, error) {
	base, edition := catalog.SplitTitle(q.Query)
	if edition != "" {
		if q.System != "" && q.System != "sw2" {
			return nil, invalid
		}
		q.System = "sw2"
	}
	if utf8.RuneCountInString(library.Normalize(base)) < 2 || !library.Title(q.Query, 120) || q.Offset < 0 || q.Offset > 2000 || q.Limit < 1 || q.Limit > 50 || q.System != "" && !slices.Contains(library.Systems, q.System) {
		return nil, invalid
	}
	rows, count := catalog.Search(q.Query, q.System, q.Offset, q.Limit)
	found := []m{}
	// Build one private lookup per search, rather than scanning the whole
	// library for each result. Only return IDs to this authenticated owner.
	refs := map[string]int{}
	manual := map[string][]int{}
	if collection != nil {
		for i := range collection.Games {
			g := &collection.Games[i]
			if g.Source != "" {
				refs[g.Source] = g.ID
				continue
			}
			k := catalog.TitleKey(g.Name)
			manual[k] = append(manual[k], g.ID)
		}
	}
	for _, row := range rows {
		v := m{"wikidata": row.Ref, "name": row.Name, "match": row.Match, "platforms": row.Platforms, "art": row.Art, "studio": row.Studio, "genre": row.Genre, "year": row.Year}
		if id, ok := refs[row.Ref]; ok {
			v["gameId"] = id
		} else if len(manual) > 0 {
			var possible []int
			for _, term := range catalog.Labels(row.Ref) {
				possible = append(possible, manual[term]...)
			}
			if len(possible) > 0 {
				slices.Sort(possible)
				possible = slices.Compact(possible)
				v["possibleIds"] = possible[:min(len(possible), 10)]
			}
		}
		found = append(found, v)
	}
	out := m{"entries": found, "total": count, "size": catalog.Size(), "offset": q.Offset, "limit": q.Limit}
	if edition != "" {
		out["edition"] = edition
		out["system"] = q.System
	}
	return out, nil
}
func (s *Server) catalogue(w http.ResponseWriter, r *http.Request, u user) error {
	var input catalogQuery
	if parse(r, &input) != nil {
		return invalid
	}
	if input.Limit == 0 {
		input.Limit = 12
	}
	if !s.allowed("lookup:"+u.owner, 120) {
		return errLimit
	}
	rec, e := load(r.Context(), s.db, u.owner)
	if e != nil {
		return e
	}
	out, e := lookup(input, &rec.Library)
	if e != nil {
		return e
	}
	compressed(w, r, out)
	return nil
}
