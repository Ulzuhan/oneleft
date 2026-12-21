package server

import "testing"

func TestDirectConnection(t *testing.T) {
	l := setup(t)
	id, key := l.key(t, "a", true)
	_, other := l.key(t, "a", true)
	read, _ := l.key(t, "a", false)
	path := "/api/v1/connections/" + id + "/access"
	on := m{"direct": true, "confirmDirect": true}
	l.send(t, key, "POST", path, on, 401)
	l.send(t, "b", "POST", path, on, 404)
	l.send(t, "a", "POST", path, m{"direct": true}, 403)
	l.send(t, "a", "POST", "/api/v1/connections/"+read+"/access", on, 403)
	if l.tool(t, key, "capabilities", m{})["directWrites"] != false {
		t.Fatal("default access")
	}
	old := m{"operation": "wish", "wish": m{"title": "Manual"}, "requestId": randID()}
	oldID, _ := l.request(t, key, "propose_gift_edit", old)
	l.send(t, "a", "POST", path, on, 200)
	l.send(t, "a", "POST", path, on, 200)
	l.send(t, "a", "POST", path, m{}, 409)
	if l.tool(t, key, "capabilities", m{})["directWrites"] != true || l.tool(t, other, "capabilities", m{})["directWrites"] != false {
		t.Fatal("incorrect scope")
	}
	if got := l.tool(t, key, "propose_gift_edit", old); got["id"] != oldID || got["status"] != "pending" {
		t.Fatal("old request executed")
	}
	l.send(t, key, "POST", toolURL+"propose_library_edit", m{"operation": "edit", "requestId": randID(), "games": []m{{"gameId": 10001, "note": "hidden"}}}, 403)
	send := func(name string, in m) m {
		in["requestId"] = randID()
		v := l.tool(t, key, name, in)
		if v["status"] != "approved" || v["requires_user_confirmation"] != false || v["review_url"] != nil {
			t.Fatal(name, v)
		}
		if l.tool(t, key, name, in)["id"] != v["id"] || l.tool(t, key, "proposal_status", m{"id": v["id"]})["status"] != "approved" {
			t.Fatal("receipt")
		}
		return v
	}
	send("propose_change", m{"op": "add_copy", "gameId": 10002, "system": "sw", "kind": "physical"})
	if len(shelf(t, l, "a").Games[1].Copies) != 1 {
		t.Fatal("copy not saved once")
	}
	for _, in := range []m{{"op": "create_list", "title": "Missing key"}, {"op": "add_copy", "title": "Unclear", "kind": "digital", "system": "sw", "unsure": true, "requestId": randID()}, {"op": "add_copy", "gameId": 10002, "system": "sw", "kind": "physical", "allowDuplicate": true, "requestId": randID()}} {
		if l.tool(t, key, "propose_change", in)["status"] != "pending" {
			t.Fatal("review expected")
		}
	}
	send("propose_library_edit", m{"operation": "list", "list": m{"label": "Collection", "games": []int{10001}}})
	send("propose_gift_edit", m{"operation": "wish", "wish": m{"title": "Public idea", "audience": "public"}})
	send("propose_profile", m{"operation": "create", "settings": m{"collection": "all", "alias": "player-one", "label": "Library", "allWishes": true, "audience": "public"}})
	pr := l.tool(t, key, "profiles", m{})["profiles"].([]any)[0].(m)
	if pr["wishes"] != float64(1) {
		t.Fatal("profile publication")
	}
	l.request(t, key, "propose_profile", m{"operation": "linkup", "profileRef": pr["profileRef"], "revision": pr["revision"]})
	send("propose_profile", m{"operation": "withdraw", "profileRef": pr["profileRef"], "revision": pr["revision"]})
	if len(l.tool(t, key, "profiles", m{})["profiles"].([]any)) != 0 {
		t.Fatal("withdrawal failed")
	}
	l.send(t, "a", "POST", path, m{"expected": m{"direct": true}}, 200)
	if l.tool(t, key, "capabilities", m{})["directWrites"] != false {
		t.Fatal("access remained")
	}
	l.request(t, key, "propose_gift_edit", m{"operation": "wish", "wish": m{"title": "Reviewed again"}})
	l.send(t, "a", "POST", path, on, 200)
	l.send(t, "a", "DELETE", "/api/v1/connections/"+id, nil, 204)
	var count int
	if e := l.s.db.QueryRow("SELECT count(*) FROM assistant_direct").Scan(&count); e != nil || count != 0 {
		t.Fatal("orphan grant")
	}
}
func TestDirectVerifiedArtwork(t *testing.T) {
	l := artLab(t, 22)
	id, key := l.key(t, "a", true)
	l.send(t, "a", "POST", "/api/v1/connections/"+id+"/access", m{"igdb": true, "direct": true, "confirmDirect": true}, 200)
	hit := l.tool(t, key, "cover_search", m{"gameId": 10001, "system": "sw"})["candidates"].([]any)[0].(m)
	in := m{"requestId": randID(), "items": []m{{"gameId": 10001, "candidate": hit["candidate"]}}}
	res := l.tool(t, key, "propose_covers", in)
	if res["status"] != "approved" || l.tool(t, key, "cover_status", m{"gameId": 10001})["entries"].([]any)[0].(m)["verifiedIGDB"] != true {
		t.Fatal(res)
	}
	l.s.cfg.IGDBClient = ""
	if l.tool(t, key, "propose_covers", in)["id"] != res["id"] {
		t.Fatal("cover receipt")
	}
	l.request(t, key, "propose_covers", m{"items": []m{{"gameId": 10001, "replace": true, "upload": true}}})
}
