package catalog

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"strings"
	"sync"
)

//go:embed review.json.gz
var queue []byte

type Comparison struct {
	Index    int      `json:"index"`
	External int      `json:"external"`
	Compared bool     `json:"compared"`
	Matched  int      `json:"matched"`
	Queue    []string `json:"queue"`
}
type audit struct {
	Date    string                `json:"date"`
	Systems map[string]Comparison `json:"systems"`
}

var review = sync.OnceValue(func() audit {
	var a audit
	r, e := gzip.NewReader(bytes.NewReader(queue))
	if e != nil {
		panic(e)
	}
	defer r.Close()
	if e = json.NewDecoder(r).Decode(&a); e != nil {
		panic(e)
	}
	return a
})

// Review joins only against the local index, so asking about candidates
// never sends a library, search or private challenge to an external service.
func Review(system, query string, offset, limit int) (string, Comparison, []Entry, int) {
	a := review()
	group := a.Systems[system]
	query = TitleKey(query)
	n := 0
	rows := []Entry{}
	for _, ref := range group.Queue {
		if query == "" && len(rows) >= limit {
			return a.Date, group, rows, len(group.Queue)
		}
		if i, ok := entries().ref[ref]; ok {
			r := entries().records[i]
			if query != "" && !strings.Contains(r.terms, query) {
				continue
			}
			if n >= offset && len(rows) < limit {
				rows = append(rows, r.entry(query))
			}
			n++
		}
	}
	return a.Date, group, rows, n
}
