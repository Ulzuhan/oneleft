package server

import (
	"archive/tar"
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/Ulzuhan/oneleft/internal/library"
)

type editDuringDownload struct {
	*httptest.ResponseRecorder
	afterFirstWrite func()
}

func (w *editDuringDownload) Write(b []byte) (int, error) {
	n, err := w.ResponseRecorder.Write(b)
	if w.afterFirstWrite != nil {
		w.afterFirstWrite()
		w.afterFirstWrite = nil
	}
	return n, err
}

func exportLab(t *testing.T) (*lab, library.Game) {
	t.Helper()
	l := setup(t)
	l.s.cfg.DB = filepath.Join(t.TempDir(), "oneleft.db")
	var jpegData bytes.Buffer
	if err := jpeg.Encode(&jpegData, image.NewRGBA(image.Rect(0, 0, 20, 28)), nil); err != nil {
		t.Fatal(err)
	}
	g := shelf(t, l, "a").Games[0]
	g.Cover = "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(jpegData.Bytes())
	l.send(t, "a", http.MethodPost, "/api/v1/changes", m{"version": 1, "games": []library.Game{g}}, 200)
	return l, g
}

func TestArchiveEditDuringDownloadKeepsOriginalCover(t *testing.T) {
	l, g := exportLab(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/archive", nil)
	w := &editDuringDownload{ResponseRecorder: httptest.NewRecorder()}
	w.afterFirstWrite = func() {
		if l.s.db.Stats().InUse != 0 {
			t.Fatal("writer still holds the database")
		}
		g.Cover = ""
		l.send(t, "a", http.MethodPost, "/api/v1/changes", m{"version": 2, "games": []library.Game{g}}, 200)
	}
	if err := l.s.exportArchive(w, req, user{owner: "a"}); err != nil {
		t.Fatal(err)
	}
	raw := w.Body.Bytes()
	if w.afterFirstWrite != nil || w.Header().Get("Content-Length") != strconv.Itoa(len(raw)) || !bytes.HasSuffix(raw, make([]byte, 1024)) {
		t.Fatal("incomplete transfer")
	}
	tr := tar.NewReader(bytes.NewReader(raw))
	count := 0
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			t.Fatal(err)
		}
		if h.Name == "photos/"+photoID(b)+".jpg" {
			count++
		}
	}
	if count != 1 {
		t.Fatal("original image missing")
	}
	if entries, e := os.ReadDir(filepath.Dir(l.s.cfg.DB)); e != nil || len(entries) != 0 {
		t.Fatal("leftover scratch archive", e)
	}
}

func TestArchiveFailurePrecedesHTTPHeaders(t *testing.T) {
	for _, mode := range []string{"missing", "mismatch", "disk", "busy"} {
		t.Run(mode, func(t *testing.T) {
			l, _ := exportLab(t)
			expected := http.StatusServiceUnavailable
			switch mode {
			case "missing", "mismatch":
				query := "DELETE FROM photos WHERE owner='a'"
				if mode == "mismatch" {
					query = "UPDATE photos SET jpeg=x'01' WHERE owner='a'"
				}
				if _, err := l.s.db.Exec(query); err != nil {
					t.Fatal(err)
				}
			case "disk":
				l.s.cfg.DB = filepath.Join(t.TempDir(), "absent", "test.db")
				expected = http.StatusInsufficientStorage
			case "busy":
				l.s.exportMu.Lock()
				defer l.s.exportMu.Unlock()
			}
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/api/v1/archive", nil)
			err := l.s.exportArchive(w, req, user{owner: "a"})
			if err == nil || w.Body.Len() != 0 || w.Header().Get("Content-Disposition") != "" {
				t.Fatal("started incomplete transfer")
			}
			bad(w, err)
			if w.Code != expected {
				t.Fatal(w.Code)
			}
		})
	}
}

type disconnect struct{ *httptest.ResponseRecorder }

func (w disconnect) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestArchiveDisconnectedClientReleasesExport(t *testing.T) {
	l, _ := exportLab(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/archive", nil)
	func() {
		defer func() {
			if recover() != http.ErrAbortHandler {
				t.Fatal("expected an aborted HTTP transfer")
			}
		}()
		_ = l.s.exportArchive(disconnect{httptest.NewRecorder()}, req, user{owner: "a"})
	}()
	ctx, cancel := context.WithCancel(req.Context())
	cancel()
	w := httptest.NewRecorder()
	if err := l.s.exportArchive(w, req.WithContext(ctx), user{owner: "a"}); !errors.Is(err, context.Canceled) || w.Header().Get("Content-Disposition") != "" {
		t.Fatal("started a canceled export", err)
	}
	req.Method = http.MethodHead
	if err := l.s.exportArchive(w, req, user{owner: "a"}); err != nil {
		t.Fatal(err)
	}
	length := w.Header().Get("Content-Length")
	if w.Body.Len() != 0 || length == "" {
		t.Fatal("HEAD must only send headers")
	}
	req.Method = http.MethodGet
	w = httptest.NewRecorder()
	if err := l.s.exportArchive(w, req, user{owner: "a"}); err != nil || length != strconv.Itoa(w.Body.Len()) {
		t.Fatal("cannot retry export", err)
	}
	if entries, err := os.ReadDir(filepath.Dir(l.s.cfg.DB)); err != nil || len(entries) != 0 {
		t.Fatal("leaked temporary file", err)
	}
}

type stopWriting struct{ left int }

func (w *stopWriting) Write(b []byte) (int, error) {
	if len(b) > w.left {
		return 0, io.ErrShortWrite
	}
	w.left -= len(b)
	return len(b), nil
}
func TestArchiveChecksLastBlock(t *testing.T) {
	l, _ := exportLab(t)
	ctx := t.Context()
	emit := func(out io.Writer) error {
		return l.s.transaction(ctx, func(tx *sql.Tx) error { return buildArchive(ctx, tx, "a", out) })
	}
	var raw bytes.Buffer
	if err := emit(&raw); err != nil {
		t.Fatal(err)
	}
	if err := emit(&stopWriting{left: raw.Len() - 512}); !errors.Is(err, io.ErrShortWrite) {
		t.Fatal(err)
	}
}
