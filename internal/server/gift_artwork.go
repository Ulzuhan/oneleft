package server

import (
	"slices"

	"github.com/Ulzuhan/oneleft/internal/catalog"
	"github.com/Ulzuhan/oneleft/internal/library"
)

// Index the owner's games, including catalogue entries without a copy. A wish
// or offer keeps its own edition data, never a second copy of the cover.
type giftGames map[string][]*library.Game

func indexGiftGames(rec *record) giftGames {
	idx := giftGames{}
	add := func(key string, g *library.Game) {
		if key == "" {
			return
		}
		list := idx[key]
		if len(list) == 0 || list[len(list)-1] != g {
			idx[key] = append(list, g)
		}
	}
	for i := range rec.Games {
		g := &rec.Games[i]
		add(g.Source, g)
		add(catalog.TitleKey(g.Name), g)
		for _, label := range catalog.Labels(g.Source) {
			add(label, g)
		}
	}
	return idx
}

func (idx giftGames) candidates(e edition) []*library.Game {
	if e.Ref != "" && len(idx[e.Ref]) > 0 {
		return idx[e.Ref]
	}
	return idx[catalog.TitleKey(e.Title)]
}

// Reject conflicting catalogue IDs, homonyms and other platforms even when
// only one of the candidates has artwork. Never use an approximate search.
func (idx giftGames) match(e edition) *library.Game {
	var found *library.Game
	for _, g := range idx.candidates(e) {
		if !sameGame(e, gameEdition(g)) {
			continue
		}
		if e.Sys != "" && !slices.Contains(g.Platforms, e.Sys) {
			continue
		}
		if found != nil && g != found {
			return nil
		}
		found = g
	}
	return found
}

// Only the signed-in library client receives these IDs. Keep them out of the
// writable shelf, public snapshots and archives.
func (idx giftGames) links(h giftShelf) map[string]int {
	out := map[string]int{}
	for _, w := range h.Wishes {
		if w.Legacy != 0 {
			out[w.ID] = w.Legacy
		} else if g := idx.match(w.edition); g != nil {
			out[w.ID] = g.ID
		}
	}
	for _, list := range [][]offer{h.Offers, h.Drafts} {
		for _, f := range list {
			if !f.Uncertain {
				if g := idx.match(f.edition); g != nil {
					out[f.ID] = g.ID
				}
			}
		}
	}
	return out
}

type wishArtwork struct {
	GameID   int  `json:"gameId,omitempty"`
	HasCover bool `json:"hasCover"`
	Verified bool `json:"verifiedIGDB"`
}

func (idx giftGames) status(w wish, art artwork) wishArtwork {
	g := idx.match(w.edition)
	if g == nil {
		return wishArtwork{}
	}
	return wishArtwork{g.ID, g.Cover != "", art.forGame(g) != ""}
}
