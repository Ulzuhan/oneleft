package server

import (
	"strings"
	"testing"

	"github.com/Ulzuhan/oneleft/internal/library"
)

func TestWishArtworkIdentity(t *testing.T) {
	r := record{}
	r.Games = []library.Game{
		{ID: 1, Name: "Untitled", Source: "Q123", Platforms: []string{"sw"}, Cover: "chosen"},
		{ID: 2, Name: "Untitled", Source: "Q456", Platforms: []string{"ps4"}},
		{ID: 3, Name: "Picross S+", Platforms: []string{"sw"}},
	}
	idx := indexGiftGames(&r)
	for _, test := range []struct {
		e    edition
		want int
	}{
		{edition{Title: "Untitled"}, 0},
		{edition{Title: "Untitled", Sys: "sw2"}, 0},
		{edition{Title: "Untitled", Sys: "sw", Ref: "Q456"}, 0},
		{edition{Title: "Untitled", Sys: "sw", Ref: "Q789"}, 0},
		{edition{Title: "Untitled", Sys: "sw"}, 1},
		{edition{Title: "Translated", Sys: "sw", Ref: "Q123"}, 1},
		{edition{Title: "Picross S", Sys: "sw"}, 0},
		{edition{Title: "Picross S+", Sys: "sw"}, 3},
	} {
		g := idx.match(test.e)
		if g == nil && test.want != 0 || g != nil && g.ID != test.want {
			t.Errorf("wrong game for %+v", test.e)
		}
	}
	if idx.match(edition{Title: "Untitled", Sys: "sw"}).Cover != "chosen" {
		t.Fatal("missing cover")
	}
	r.Games[0].Cover = "updated"
	if idx.match(edition{Title: "Untitled", Sys: "sw"}).Cover != "updated" {
		t.Fatal("stale cached cover")
	}
}
func TestWishArtworkSnapshot(t *testing.T) {
	l := artLab(t, 22)
	artGame(t, l, igdbPath+"coTest")
	g := shelf(t, l, "a").Games[0]
	id := newWish(t, l, g.Name, "public")
	other := newWish(t, l, "Unreleased private wish", "private")
	f := listing()
	f["title"] = g.Name
	listingID := edit(t, l, m{"action": "offer", "target": id, "offer": f}, 200)["id"].(string)
	data := l.send(t, "a", "GET", giftsAPI, nil, 200)
	links := data["gameIds"].(m)
	if links[id] != float64(g.ID) || links[listingID] != float64(g.ID) || links[other] != nil {
		t.Fatal("private wish or offer not linked")
	}
	_, key := l.key(t, "a", true)
	for _, pair := range [][2]string{{"gift_ideas", "ideas"}, {"gift_details", "entries"}} {
		result := l.tool(t, key, pair[0], m{"query": g.Name})
		row := result[pair[1]].([]any)[0].(m)
		if row["gameId"] != float64(g.ID) || row["verifiedIGDB"] != true || row["hasCover"] != true || strings.Contains(string(encoded(row)), "/api/v1/") {
			t.Fatalf("bad MCP artwork status %v", pair)
		}
	}
	plan := boardPlan(t, l, "public")
	plan["plan"].(m)["collection"] = "none"
	board := publish(t, l, plan)
	get := func() m { return l.send(t, "", "GET", boardsAPI+"/"+board, nil, 200)["view"].(m) }
	v := get()
	if len(v["owned"].([]any)) != 0 || len(v["wishes"].([]any)) != 1 || strings.Contains(string(encoded(v)), "/api/v1/photos/") || strings.Contains(string(encoded(v)), "gameId") {
		t.Fatal("snapshot leaked private data")
	}
	token, _ := v["wishes"].([]any)[0].(m)["poster"].(string)
	if !giftID.MatchString(token) {
		t.Fatal("wish-only profile missing artwork")
	}
	if !strings.Contains(l.send(t, "", "GET", "/api/v1/directory", nil, 200)["raw"].(string), posterField(token)) {
		t.Fatal("wish-only directory cover")
	}
	if l.tool(t, key, "profiles", m{})["profiles"].([]any)[0].(m)["artworkTitles"] != float64(1) {
		t.Fatal("wish-only profile count")
	}
	path := "/api/v1/artwork/" + token
	l.send(t, "", "GET", path, nil, 200)
	newWish(t, l, "Another unrelated wish", "private")
	if string(encoded(get())) != string(encoded(v)) {
		t.Fatal("unrelated shelf edit removed published wish")
	}
	edit(t, l, m{"action": "removeWish", "id": id}, 200)
	l.send(t, "", "GET", path, nil, 404)
}
func TestPrivateImageStaysOffPublicWish(t *testing.T) {
	l := artLab(t, 22)
	artGame(t, l, dataJPEG(t, 22))
	g := shelf(t, l, "a").Games[0]
	id := newWish(t, l, g.Name, "public")
	data := l.send(t, "a", "GET", giftsAPI, nil, 200)
	if data["gameIds"].(m)[id] != float64(g.ID) {
		t.Fatal("owner should see existing cover")
	}
	p := boardPlan(t, l, "public")
	b := publish(t, l, p)
	v := l.send(t, "", "GET", boardsAPI+"/"+b, nil, 200)["view"].(m)
	if strings.Contains(string(encoded(v)), "poster") || strings.Contains(string(encoded(v)), "/api/v1/photos/") {
		t.Fatal("private upload in public view")
	}
}
func TestLinkExistingPublicWishes(t *testing.T) {
	l := artLab(t, 22)
	g := shelf(t, l, "a").Games[0]
	newWish(t, l, g.Name, "public")
	plan := boardPlan(t, l, "public")
	p := plan["plan"].(m)
	p["collection"] = "none"
	p["alias"] = "qa-wishes"
	board := publish(t, l, plan)
	artGame(t, l, igdbPath+"coTest")
	newWish(t, l, "Unpublished", "public")
	for _, apply := range []bool{false, true, true} {
		report, e := l.s.VerifyPublicArt(t.Context(), "@qa-wishes", apply)
		if e != nil || !apply && report.Updated != 0 {
			t.Fatal(report, e)
		}
		items := l.send(t, "", "GET", boardsAPI+"/"+board, nil, 200)["view"].(m)["wishes"].([]any)
		if len(items) != 1 || (items[0].(m)["poster"] != nil) != apply {
			t.Fatal("incorrect public projection")
		}
	}
}
