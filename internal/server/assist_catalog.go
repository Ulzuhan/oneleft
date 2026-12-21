package server

import (
	"context"
	"github.com/Ulzuhan/oneleft/internal/catalog"
	"github.com/Ulzuhan/oneleft/internal/library"
	"github.com/Ulzuhan/oneleft/internal/platform"
	"net/http"
)

type reviewQuery struct {
	System string `json:"system"`
	Query  string `json:"query,omitempty"`
	Offset int    `json:"offset,omitempty"`
	Limit  int    `json:"limit,omitempty" jsonschema:"At most 50"`
}

func (s *Server) exclusiveCatalog(ctx context.Context, c grant, q reviewQuery) (m, error) {
	sys, ok := platform.Resolve(q.System)
	if !ok || q.Limit < 0 || q.Limit > 50 || q.Offset < 0 || q.Offset > 150000 || !library.Bounded(q.Query, 120) {
		return nil, invalid
	}
	if q.Limit == 0 {
		q.Limit = 20
	}
	rec, e := load(ctx, s.db, c.owner)
	if e != nil {
		return nil, e
	}
	date, coverage, rows, total := catalog.Review(sys, q.Query, q.Offset, q.Limit)
	refs := map[string]*library.Game{}
	manual := map[string]bool{}
	checked := 0
	for i := range rec.Games {
		g := &rec.Games[i]
		if g.Exclusive(sys, false) {
			checked++
		}
		if g.Source != "" {
			refs[g.Source] = g
		} else if g.Collected(sys, false) {
			manual[catalog.TitleKey(g.Name)] = true
		}
	}
	items := []m{}
	for _, v := range rows {
		entry := m{"wikidata": v.Ref, "name": v.Name, "year": v.Year, "studio": v.Studio, "source": "https://www.wikidata.org/wiki/" + v.Ref}
		if g, ok := refs[v.Ref]; ok {
			entry["gameId"], entry["collected"] = g.ID, g.Collected(sys, false)
		}
		for _, k := range catalog.Labels(v.Ref) {
			if manual[k] {
				entry["possibleCopy"] = true
			}
		}
		items = append(items, entry)
	}
	result := m{"system": sys, "date": date, "compared": coverage.Compared, "singleIndex": coverage.Index, "singleIGDB": coverage.External,
		"overlap": coverage.Matched, "reviewedOverlap": coverage.Matched - len(coverage.Queue), "pending": len(coverage.Queue), "reviewed": checked, "entries": items, "total": total, "offset": q.Offset,
		"completeCatalogue": false, "confirmed": false, "criteria": "Unreviewed single-platform records with a unique exact normalized title and year in both sources. Ports, regional differences, incomplete data and other names can mislead. Zero pending only means the current overlap is reviewed. Other releases may be absent. Use console_challenge for reviewed goals and library_get for both sources when available."}
	if sys == "sw" || sys == "sw2" {
		result["reference"] = "https://nswitchex.com/es/#all-time-exclusives"
		result["referenceScope"] = "Independent physical release guide for Spain. Its definition can include announced titles and cross-generation releases."
	}
	return result, nil
}
func (s *Server) catalogReview(w http.ResponseWriter, r *http.Request, u user) error {
	var q reviewQuery
	if parse(r, &q) != nil {
		return invalid
	}
	if !s.allowed("catalog-review:"+u.owner, 120) {
		return errLimit
	}
	out, e := s.exclusiveCatalog(r.Context(), grant{owner: u.owner}, q)
	if e != nil {
		return e
	}
	respond(w, 200, out)
	return nil
}
