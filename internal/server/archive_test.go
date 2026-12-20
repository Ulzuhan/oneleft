package server

import (
	"archive/tar"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Ulzuhan/oneleft/internal/library"
)

func putArchivePhoto(t *testing.T, l *lab, actor, path string, b []byte, want int) {
	t.Helper()
	r := httptest.NewRequest("POST", l.s.cfg.Origin+path, bytes.NewReader(b))
	sid := l.cookies[actor]
	r.AddCookie(&http.Cookie{Name: l.s.cookieName("session"), Value: sid})
	r.Header.Set("Origin", l.s.cfg.Origin)
	r.Header.Set("X-Kai-Session", hash("api/"+sid))
	r.Header.Set("Content-Type", "image/jpeg")
	w := httptest.NewRecorder()
	l.s.ServeHTTP(w, r)
	if w.Code != want {
		t.Fatalf("file upload %d, expected %d", w.Code, want)
	}
}
func TestArchiveOwnerRoundTrip(t *testing.T) {
	l := setup(t)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 20, 28)), nil); err != nil {
		t.Fatal(err)
	}
	g := shelf(t, l, "a").Games[0]
	g.Cover = "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	g.Copies[0].Photo = g.Cover
	g.Copies[0].Region = "ES"
	g.Copies[0].Condition = ""
	g.Copies[0].Price = "0"
	g.Rating = 8
	l.send(t, "a", "POST", "/api/v1/changes", m{"version": 1, "games": []library.Game{g}, "lists": []library.List{{ID: "trophy", Label: "Private", Games: []int{g.ID}}}}, 200)
	_, key := l.key(t, "a", true)
	share := l.send(t, "a", "POST", "/api/v1/shares", m{"version": 2, "scope": "profile", "audience": "link"}, 201)
	l.send(t, key, "GET", "/api/v1/archive", nil, 401)
	l.send(t, "", "GET", "/api/v1/archive", nil, 401)
	file := l.send(t, "a", "GET", "/api/v1/archive", nil, 200)["raw"].(string)
	if strings.Contains(file, key) || strings.Contains(file, share["id"].(string)) || strings.Contains(file, l.cookies["a"]) || !strings.HasSuffix(file, strings.Repeat("\000", 1024)) {
		t.Fatal("private credentials or incomplete file")
	}
	tr := tar.NewReader(strings.NewReader(file))
	parts := map[string][]byte{}
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		data, e := io.ReadAll(tr)
		if e != nil {
			t.Fatal(e)
		}
		parts[h.Name] = data
	}
	var in archiveData
	if len(parts) != 3 || string(parts["library.sha256"]) != photoID(parts["library.json"]) || json.Unmarshal(parts["library.json"], &in) != nil || in.Format != archiveVersion {
		t.Fatal("bad archive")
	}
	original := shelf(t, l, "a")
	if !bytes.Equal(encoded(original.Library), encoded(in.Library)) {
		t.Fatal("lossy export")
	}
	l.send(t, "b", "POST", "/api/v1/archive/preview", m{"version": 2, "archive": in}, 409)
	p := l.send(t, "b", "POST", "/api/v1/archive/preview", m{"version": 1, "archive": in}, 200)
	if len(p["files"].([]any)) != 1 || !p["result"].(map[string]any)["fresh"].(bool) {
		t.Fatal("bad preview")
	}
	base := "/api/v1/archive/" + p["id"].(string)
	path := p["files"].([]any)[0].(string)
	data := parts["photos/"+path+".jpg"]
	if photoID(data) != path {
		t.Fatal("unexpected photo id")
	}
	url := base + "/photo/" + path
	l.send(t, "a", "POST", base+"/apply", m{"version": 2}, 404)
	l.send(t, "b", "POST", base+"/apply", m{"version": 1}, 409)
	putArchivePhoto(t, l, "a", url, data, 409)
	putArchivePhoto(t, l, "b", url, []byte{1, 2, 3}, 400)
	putArchivePhoto(t, l, "b", url, data, 204)
	putArchivePhoto(t, l, "b", url, data, 204)
	if shelf(t, l, "b").Version != 1 {
		t.Fatal("preview wrote to library")
	}
	l.send(t, "b", "POST", base+"/apply", m{"version": 1}, 200)
	l.send(t, "b", "POST", base+"/apply", m{"version": 1}, 404)
	saved := shelf(t, l, "b")
	if !bytes.Equal(encoded(original.Library), encoded(saved.Library)) {
		t.Fatal("books, copies, metadata or lists changed")
	}
	if l.send(t, "b", "GET", "/api/v1/photos/"+path, nil, 200)["raw"].(string) != string(data) {
		t.Fatal("photo missing")
	}
	for _, q := range []string{"SELECT count(*) FROM connections WHERE owner='b'", "SELECT count(*) FROM shares WHERE owner='b'", "SELECT count(*) FROM restore_files"} {
		var n int
		if e := l.s.db.QueryRow(q).Scan(&n); e != nil || n != 0 {
			t.Fatalf("unexpected restored state %v (%d)", e, n)
		}
	}
	again := l.send(t, "b", "POST", "/api/v1/archive/preview", m{"version": 2, "archive": in}, 200)
	if again["result"].(map[string]any)["skipped"] != float64(1) {
		t.Fatal("did not recognize duplicate")
	}
	l.send(t, "b", "POST", "/api/v1/changes", m{"version": 2, "bio": "keep later change"}, 200)
	l.send(t, "b", "POST", "/api/v1/archive/"+again["id"].(string)+"/apply", m{"version": 2}, 409)
	if shelf(t, l, "b").Bio != "keep later change" {
		t.Fatal("overwrote later edit")
	}
	l.send(t, "b", "DELETE", "/api/v1/archive/"+again["id"].(string), nil, 204)
}
func TestArchiveConservativeImport(t *testing.T) {
	l := setup(t)
	rec := shelf(t, l, "a")
	other := library.New("elsewhere")
	other.Games[0].Copies = []library.Copy{{ID: "foreign", Sys: "sw", Kind: "physical", Price: "500"}}
	other.Games[1].Copies = []library.Copy{{ID: "gift", Sys: "sw", Kind: "physical", Price: "0"}}
	other.Lists = []library.List{{ID: "hand", Label: "Extras", Games: []int{other.Games[0].ID, other.Games[1].ID}}}
	result, e := prepareRestore(&rec, other)
	if e != nil || result.Skipped != 1 || result.Titles != 1 || result.Copies != 1 || result.Lists != 1 || rec.Games[0].Copies[0].ID != "first" || rec.Games[1].Copies[0].Price != "0" || len(rec.Lists[0].Games) != 1 || rec.Alias != "a" {
		t.Fatalf("lossy import %+v, %v", result, e)
	}
	other.Games[0].Cover = "/etc/private"
	if _, e = prepareRestore(&rec, other); e == nil {
		t.Fatal("bad photo id accepted")
	}
}
func TestUploadHeadroomAndLimits(t *testing.T) {
	l := setup(t)
	tx, e := l.s.db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	if e = fitUpload(tx, uploadHighWater, uploadHighWater); e != errCapacity {
		t.Fatal("accepted full store", e)
	}
	if e = fitUpload(tx, 1, uploadHighWater); e != nil {
		t.Fatal("denied normal upload", e)
	}
	var photos library.Library
	for i := 0; i < 2049; i++ {
		photos.Games = append(photos.Games, library.Game{Cover: "/api/v1/photos/" + photoID(encoded(i))})
	}
	if e = updatePhotos(tx, "a", &photos, nil); e != errCapacity {
		t.Fatal("reference limit not applied", e)
	}
	if _, _, e := toJPEG("data:image/jpeg;base64," + strings.Repeat("A", 670004)); e != invalid {
		t.Fatal("oversized jpeg accepted")
	}
	if _, _, e := toJPEG("data:image/jpeg;base64,eHl6"); e != invalid {
		t.Fatal("invalid jpeg accepted")
	}
}
func TestExtraCopyRequiresExactOptIn(t *testing.T) {
	l := setup(t)
	other := library.New("test")
	other.Games[0].Copies = []library.Copy{{ID: "exact", Kind: "physical", Sys: "sw"}, {ID: "digital", Kind: "digital", Sys: "sw", Store: "eShop"}}
	other.Wish = []int{10002}
	other.Games[0].Note = "not my note"
	rec := shelf(t, l, "a")
	prev, e := prepareRestore(&rec, other)
	if e != nil || prev.Copies != 0 || prev.Wishes != 1 || len(prev.Candidates) != 1 || prev.Candidates[0].Kind != "digital" {
		t.Fatal(prev, e)
	}
	rec = shelf(t, l, "a")
	if _, e := prepareRestore(&rec, other, "unknown"); e != conflict {
		t.Fatal("choice mismatch")
	}
	rec = shelf(t, l, "a")
	out, e := prepareRestore(&rec, other, prev.Candidates[0].Key)
	if e != nil || out.Copies != 1 || out.Titles != 0 || rec.Games[0].Note != "do not share" || rec.Games[0].Copies[0].Price != "29.95" || rec.Games[0].Copies[1].Store != "eShop" {
		t.Fatal(out, e)
	}
	if out, e := prepareRestore(&rec, other); e != nil || out.Copies != 0 || len(out.Candidates) != 0 {
		t.Fatal("imported twice")
	}
}
