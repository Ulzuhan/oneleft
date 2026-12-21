package platform

import (
	_ "embed"
	"encoding/json"
	"slices"
)

//go:embed igdb.json
var mapping []byte

var igdbIDs = func() map[string][]int {
	var platforms map[string][]int
	if json.Unmarshal(mapping, &platforms) != nil || len(platforms) != len(Codes()) {
		panic("invalid IGDB mapping")
	}
	for code := range platforms {
		if !Known(code) {
			panic("unknown platform in IGDB mapping")
		}
	}
	return platforms
}()

func IGDB(code string) []int { return slices.Clone(igdbIDs[code]) }
