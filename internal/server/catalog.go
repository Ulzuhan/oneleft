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
	if utf8.RuneCountInString(library.Normalize(q.Query)) < 2 || !library.Title(q.Query, 120) || q.Offset < 0 || q.Offset > 2000 || q.Limit < 1 || q.Limit > 50 || q.System != "" && !slices.Contains(library.Systems, q.System) {
		return nil, invalid
	}
	rows, count := catalog.Search(q.Query, q.System, q.Offset, q.Limit)
	found := []m{}
	for _, row := range rows {
		v := m{"wikidata": row.Ref, "name": row.Name, "match": row.Match, "platforms": row.Platforms, "art": row.Art, "studio": row.Studio, "genre": row.Genre, "year": row.Year}
		if collection != nil {
			if g := collection.FindSource(row.Ref); g != nil {
				v["gameId"] = g.ID
			}
		}
		found = append(found, v)
	}
	return m{"entries": found, "total": count, "size": catalog.Size(), "offset": q.Offset, "limit": q.Limit}, nil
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
	out, e := lookup(input, nil)
	if e != nil {
		return e
	}
	compressed(w, r, out)
	return nil
}
