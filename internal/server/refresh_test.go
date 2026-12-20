package server

import (
	"bytes"
	"testing"

	"github.com/Ulzuhan/oneleft/internal/library"
)

func TestRefreshExplicitOneURL(t *testing.T) {
	for _, aud := range []string{"public", "link", "invite"} {
		t.Run(aud, func(t *testing.T) {
			l := setup(t)
			body := m{"version": 1, "audience": aud, "scope": "profile"}
			reader := ""
			if aud == "invite" {
				body["invite"] = handle("b")
				reader = "b"
			}
			link := l.send(t, "a", "POST", "/api/v1/shares", body, 201)
			p := "/api/v1/shares/" + link["id"].(string)
			old := l.send(t, reader, "GET", p, nil, 200)
			g := shelf(t, l, "a").Games[1]
			g.Copies = []library.Copy{{ID: "extra", Kind: "physical", Sys: "sw", Price: "97", Store: "only here"}}
			l.send(t, "a", "POST", "/api/v1/changes", m{"games": []library.Game{g}, "version": 1, "bio": "Another bio"}, 200)
			if !bytes.Equal(encoded(old), encoded(l.send(t, reader, "GET", p, nil, 200))) {
				t.Fatal("shared without a decision")
			}
			l.send(t, "b", "POST", p+"/refresh", m{"version": 1}, 404)
			l.send(t, "a", "POST", p+"/refresh", m{"version": 2, "audience": "public"}, 400)
			l.send(t, "a", "POST", p+"/refresh", m{"version": 1}, 409)
			prev := l.send(t, "a", "POST", p+"/refresh", m{"version": 2}, 200)
			data := encoded(prev["after"])
			for _, private := range []string{g.Name, "do not share", "secret shop", "only here", "29.95", "my review"} {
				if bytes.Contains(data, []byte(private)) {
					t.Fatal("non-selected or private data")
				}
			}
			if !bytes.Equal(encoded(old), encoded(l.send(t, reader, "GET", p, nil, 200))) {
				t.Fatal("preview changed URL")
			}
			l.send(t, "a", "POST", p+"/refresh", m{"version": 2, "reviews": true, "revision": prev["revision"]}, 409)
			l.send(t, "a", "POST", p+"/refresh", m{"version": 2, "revision": prev["revision"]}, 200)
			l.send(t, "a", "POST", p+"/refresh", m{"version": 2, "revision": prev["revision"]}, 409)
			if !bytes.Equal(data, encoded(l.send(t, reader, "GET", p, nil, 200))) {
				t.Fatal("published data differs from preview")
			}
			if aud == "invite" {
				l.send(t, "", "GET", p, nil, 401)
			}
			l.send(t, "a", "DELETE", p, nil, 204)
			l.send(t, reader, "GET", p, nil, 404)
			l.send(t, "a", "POST", p+"/refresh", m{"version": 2, "revision": prev["revision"]}, 404)
		})
	}
}
