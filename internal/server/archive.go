package server

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image/jpeg"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Ulzuhan/oneleft/internal/library"
)

// Archive data is deliberately independent from owner identifiers, sessions,
// connections, history, snapshots, live proposals and other server state.
type archiveData struct {
	Gifts   *giftShelf      `json:"gifts,omitempty"`
	Format  string          `json:"format"`
	Library library.Library `json:"library"`
}

const archiveVersion = "oneleft/1"

var validJPEGID = regexp.MustCompile("^[a-f0-9]{64}$")

func (s *Server) archiveRoutes() {
	s.private("GET /api/v1/archive", s.exportArchive)
	s.private("POST /api/v1/archive/preview", s.archivePreview)
	s.private("POST /api/v1/archive/{id}/photo/{file}", s.archiveFile)
	s.private("POST /api/v1/archive/{id}/apply", s.archiveApply)
	s.private("DELETE /api/v1/archive/{id}", s.discardArchive)
}
func imageIDs(l *library.Library) []string {
	unique := map[string]bool{}
	add := func(path string) {
		if path != "" {
			unique[strings.TrimPrefix(path, "/api/v1/photos/")] = true
		}
	}
	for i := range l.Games {
		g := &l.Games[i]
		add(g.Cover)
		for _, c := range g.Copies {
			add(c.Photo)
		}
	}
	out := make([]string, 0, len(unique))
	for key := range unique {
		out = append(out, key)
	}
	slices.Sort(out)
	return out
}
func photoID(b []byte) string { v := sha256.Sum256(b); return hex.EncodeToString(v[:]) }
func (s *Server) exportArchive(w http.ResponseWriter, r *http.Request, u user) error {
	if !s.allowed("export:"+u.owner, 5) {
		return errLimit
	}
	ctx := r.Context()
	rec, e := load(ctx, s.db, u.owner)
	if e != nil {
		return e
	}
	if e = rec.Validate(); e != nil {
		return e
	}
	h, e := readShelf(ctx, s.db, u.owner)
	if e != nil {
		return e
	}
	archive := archiveData{Format: archiveVersion, Library: rec.Library, Gifts: exportGifts(h)}
	if archive.Gifts != nil {
		archive.Format = "oneleft/2"
	}
	photos := imageIDs(&rec.Library)
	w.Header().Set("Content-Type", "application/x-tar")
	w.Header().Set("Content-Disposition", `attachment; filename="OneLeft-`+time.Now().UTC().Format(time.DateOnly)+`.tar"`)
	ctrl := http.NewResponseController(w)
	stream := tar.NewWriter(w)
	write := func(name string, raw []byte) error {
		// Never hold a database transaction open while waiting for the network.
		_ = ctrl.SetWriteDeadline(time.Now().Add(45 * time.Second))
		if err := stream.WriteHeader(&tar.Header{Name: name, Mode: 0600, Size: int64(len(raw)), ModTime: time.Now(), Format: tar.FormatUSTAR}); err != nil {
			return err
		}
		_, err := stream.Write(raw)
		return err
	}
	raw := encoded(archive)
	if write("library.json", raw) != nil {
		return nil
	}
	if write("library.sha256", []byte(photoID(raw))) != nil {
		return nil
	}
	for _, id := range photos {
		var data []byte
		if e = s.db.QueryRowContext(ctx, "SELECT jpeg FROM photos WHERE owner=? AND id=?", u.owner, id).Scan(&data); e != nil || photoID(data) != id {
			return nil
		}
		if write("photos/"+id+".jpg", data) != nil {
			return nil
		}
	}
	return closeArchive(stream)
}
func closeArchive(t *tar.Writer) error {
	// A truncated file lacks the two terminal blocks. Never append a JSON error.
	_ = t.Close()
	return nil
}

type archiveOption struct {
	Key     string `json:"key"`
	Title   string `json:"title"`
	System  string `json:"system"`
	Kind    string `json:"kind"`
	Edition string `json:"edition"`
	Region  string `json:"region"`
	Store   string `json:"store"`
}
type restoreResult struct {
	Editions   int             `json:"editions"`
	Offers     int             `json:"offers"`
	GiftLists  int             `json:"giftLists"`
	Candidates []archiveOption `json:"candidates,omitempty"`
	Wishes     int             `json:"wishes"`
	Fresh      bool            `json:"fresh"`
	Copies     int             `json:"copies"`
	Titles     int             `json:"titles"`
	Lists      int             `json:"lists"`
	Skipped    int             `json:"skipped"`
	Examples   []string        `json:"examples"`
}

func (v *restoreResult) skip(name string) {
	v.Skipped++
	if len(v.Examples) < 12 {
		v.Examples = append(v.Examples, name)
	}
}
func copyCount(l *library.Library) (int, int) {
	titles, n := 0, 0
	for _, g := range l.Games {
		if len(g.Copies) > 0 {
			titles++
			n += len(g.Copies)
		}
	}
	return titles, n
}
func validArchive(l *library.Library) error {
	if len(l.Games) > 50000 || len(l.Milestones) > 256 {
		return invalid
	}
	for k, v := range l.Milestones {
		if !library.Title(k, 72) || (v.At < 1 && !(v.Previous && v.At == 0 && v.Selection == "2026.12-2")) || v.At > now()+86400 || v.Target < 1 || v.Target > 50000 || !library.Title(v.Selection, 48) {
			return invalid
		}
	}
	for i := range l.Games {
		g := &l.Games[i]
		if g.Touched < 0 || g.Touched > 4102444800000 || g.ID < 1 || g.ID > 1000000000 {
			return invalid
		}
		if g.Source != "" && len(g.Source) > 13 {
			return invalid
		}
	}
	l.Catalog()
	if e := l.Validate(); e != nil {
		return invalid
	}
	if len(imageIDs(l)) > 2048 || len(encoded(l)) > 24<<20 {
		return errLimit
	}
	return nil
}

// In an existing collection, only add unmatched titles. Never replace an
// existing edition, progress, a private image, a list or a profile by name.
func prepareRestore(rec *record, in library.Library, choices ...string) (restoreResult, error) {
	requested := make(map[string]bool, len(choices))
	for _, key := range choices {
		requested[key] = true
	}
	oldWish := len(rec.Wish)
	result := restoreResult{Examples: []string{}}
	if e := validArchive(&in); e != nil {
		return result, e
	}
	oldTitles, oldCopies := copyCount(&rec.Library)
	if rec.Version == 1 && oldCopies == 0 && len(rec.Lists) == 0 && len(rec.Wish) == 0 {
		result.Fresh = true
		rec.Library = in
	} else {
		names := map[string]bool{}
		sources := map[string]int{}
		apps := map[int64]bool{}
		idMap := map[int]int{}
		for _, g := range rec.Games {
			if g.Source != "" {
				sources[g.Source] = g.ID
			}
			if g.Steam != nil {
				apps[g.Steam.AppID] = true
			}
			if len(g.Copies) > 0 || !g.Verified {
				names[library.Normalize(g.Name)] = true
			}
		}
		next := rec.Next()
		for _, g := range in.Games {
			if len(g.Copies) == 0 && !slices.Contains(in.Wish, g.ID) {
				continue
			}
			before := g.ID
			if id, ok := sources[g.Source]; ok && g.Source != "" {
				match := rec.Find(id)
				if len(match.Copies) > 0 && len(g.Copies) > 0 {
					skipped, added := false, false
					for _, c := range g.Copies {
						if duplicate(match.CheckCopy(c)) || slices.ContainsFunc(match.Copies, func(v library.Copy) bool { return v.ID == c.ID }) ||
							g.Steam != nil && g.Steam.CopyID == c.ID || !slices.Contains(match.Platforms, c.Sys) || match.Verified && c.Kind == "physical" && !match.Physical || len(match.Copies) >= 100 {
							skipped = true
							continue
						}
						key := g.Source + "/" + c.ID
						result.Candidates = append(result.Candidates, archiveOption{key, match.Name, c.Sys, c.Kind, c.Edition, c.Region, c.Store})
						if requested[key] {
							match.Copies = append(match.Copies, c)
							delete(requested, key)
							added = true
						}
					}
					if skipped || !added {
						result.skip(match.Name)
					}
					continue
				}
			}
			if names[library.Normalize(g.Name)] || g.Steam != nil && apps[g.Steam.AppID] {
				result.skip(g.Name)
				continue
			}
			if id, ok := sources[g.Source]; ok {
				existing := rec.Find(id)
				if !existing.Verified || len(existing.Copies) > 0 || existing.Touched != 0 || existing.Cover != "" || existing.Note != "" || existing.Description != "" || existing.Review != "" || slices.Contains(rec.Wish, id) {
					result.skip(g.Name)
					continue
				}
				g.ID = id
				*existing = g
			} else {
				if g.Verified {
					return result, conflict
				}
				g.ID = next
				next++
				rec.Games = append(rec.Games, g)
			}
			names[library.Normalize(g.Name)] = true
			idMap[before] = g.ID
		}
		for _, id := range in.Wish {
			if k := idMap[id]; k != 0 {
				rec.Wish = append(rec.Wish, k)
			}
		}
		for _, l := range in.Lists {
			if slices.ContainsFunc(rec.Lists, func(v library.List) bool { return v.ID == l.ID || strings.EqualFold(v.Label, l.Label) }) {
				continue
			}
			ids := []int{}
			for _, id := range l.Games {
				if k := idMap[id]; k != 0 {
					ids = append(ids, k)
				}
			}
			if len(ids) > 0 {
				l.Games = ids
				rec.Lists = append(rec.Lists, l)
				result.Lists++
			}
		}
	}
	if len(requested) > 0 {
		return result, conflict
	}
	result.Wishes = max(0, len(rec.Wish)-oldWish)
	if e := rec.Validate(); e != nil {
		return result, e
	}
	titles, copies := copyCount(&rec.Library)
	result.Copies = copies - oldCopies
	result.Titles = titles - oldTitles
	if result.Fresh {
		result.Lists = len(in.Lists)
	}
	return result, nil
}
func (s *Server) archivePreview(w http.ResponseWriter, r *http.Request, u user) error {
	if !s.allowed("restore:"+u.owner, 6) {
		return errLimit
	}
	var in struct {
		Version       int         `json:"version"`
		Archive       archiveData `json:"archive"`
		IncludeCopies []string    `json:"includeCopies"`
	}
	if parse(r, &in) != nil || !among(in.Archive.Format, archiveVersion, "oneleft/2") || (in.Archive.Gifts != nil) != (in.Archive.Format == "oneleft/2") {
		return invalid
	}
	ctx := r.Context()
	rec, e := load(ctx, s.db, u.owner)
	if e != nil {
		return e
	}
	if rec.Version != in.Version {
		return conflict
	}
	out, e := prepareRestore(&rec, in.Archive.Library, in.IncludeCopies...)
	if e != nil {
		return e
	}
	raw := encoded(rec.Library)
	if len(raw) > 24<<20 {
		return errLimit
	}
	required := imageIDs(&rec.Library)
	if len(required) > 2048 {
		return errLimit
	}
	ids := []string{}
	id := randID()
	e = s.transaction(ctx, func(tx *sql.Tx) error {
		if _, e := tx.Exec("DELETE FROM restore_plans WHERE owner=?", u.owner); e != nil {
			return e
		}
		if e := fitUpload(tx, int64(len(raw)), uploadHighWater); e != nil {
			return e
		}
		if _, e := tx.Exec("INSERT INTO restore_plans VALUES(?,?,?,?,?)", id, u.owner, rec.Version, raw, now()+3600); e != nil {
			return e
		}
		if e := stageGifts(ctx, tx, u.owner, id, in.Archive.Gifts, &out); e != nil {
			return e
		}
		for _, k := range required {
			if !validJPEGID.MatchString(k) {
				return invalid
			}
			res, e := tx.Exec("INSERT INTO restore_files(plan,id) SELECT ?,? WHERE NOT EXISTS (SELECT 1 FROM photos WHERE owner=? AND id=?)", id, k, u.owner, k)
			if e != nil {
				return e
			}
			if n, _ := res.RowsAffected(); n == 1 {
				ids = append(ids, k)
			}
		}
		return nil
	})
	if e == nil {
		respond(w, 200, m{"id": id, "files": ids, "result": out})
	}
	return e
}
func (s *Server) archiveFile(w http.ResponseWriter, r *http.Request, u user) error {
	if r.Header.Get("Content-Type") != "image/jpeg" {
		return invalid
	}
	id, file := r.PathValue("id"), r.PathValue("file")
	if !validJPEGID.MatchString(file) {
		return invalid
	}
	b, e := io.ReadAll(r.Body)
	if e != nil || photoID(b) != file {
		return invalid
	}
	slot, e := s.pictureSlot(r.Context())
	if e != nil {
		return e
	}
	defer slot()
	cfg, e := jpeg.DecodeConfig(bytes.NewReader(b))
	if e != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width*cfg.Height > 10000000 || cfg.Width > 6000 || cfg.Height > 6000 {
		return invalid
	}
	if _, e := jpeg.Decode(bytes.NewReader(b)); e != nil {
		return invalid
	}
	e = s.transaction(r.Context(), func(tx *sql.Tx) error {
		var reserved int64
		if e := tx.QueryRow("SELECT coalesce(sum(length(jpeg)),0) FROM restore_files WHERE plan=? AND id<>?", id, file).Scan(&reserved); e != nil {
			return e
		}
		if e := fitUpload(tx, reserved+2*int64(len(b)), uploadHighWater); e != nil {
			return e
		}
		res, e := tx.ExecContext(r.Context(), `UPDATE restore_files SET jpeg=? WHERE plan=? AND id=? AND EXISTS(SELECT 1 FROM restore_plans p JOIN owners o ON p.owner=o.owner WHERE p.id=? AND p.owner=? AND p.expires>? AND p.version=o.version)`, b, id, file, id, u.owner, now())
		if e != nil {
			return e
		}
		if n, _ := res.RowsAffected(); n != 1 {
			return conflict
		}

		return nil
	})
	if e != nil {
		return e
	}
	w.WriteHeader(204)
	return nil
}
func (s *Server) archiveApply(w http.ResponseWriter, r *http.Request, u user) error {
	var in struct {
		Version int `json:"version"`
	}
	if parse(r, &in) != nil {
		return invalid
	}
	ctx := r.Context()
	id := r.PathValue("id")
	e := s.transaction(ctx, func(tx *sql.Tx) error {
		return applyArchive(ctx, tx, u.owner, id, in.Version)
	})
	if errors.Is(e, sql.ErrNoRows) {
		return errNotFound
	}
	if e == nil {
		respond(w, 200, m{"saved": true})
	}
	return e
}
func (s *Server) discardArchive(w http.ResponseWriter, r *http.Request, u user) error {
	_, e := s.db.ExecContext(r.Context(), "DELETE FROM restore_plans WHERE id=? AND owner=?", r.PathValue("id"), u.owner)
	if e == nil {
		w.WriteHeader(204)
	}
	return e
}

func applyArchive(ctx context.Context, tx *sql.Tx, owner, id string, expected int) error {
	var b []byte
	var version, pending int
	if e := tx.QueryRow("SELECT version,collection,(SELECT count(*) FROM restore_files WHERE plan=? AND jpeg IS NULL) FROM restore_plans WHERE owner=? AND id=? AND expires>?", id, owner, id, now()).Scan(&version, &b, &pending); e != nil {
		return e
	}
	if pending > 0 || version != expected {
		return conflict
	}
	rec, e := load(ctx, tx, owner)
	if e != nil {
		return e
	}
	if rec.Version != version {
		return conflict
	}
	rec.Library = library.Library{}
	if json.Unmarshal(b, &rec.Library) != nil {
		return invalid
	}
	if e = validArchive(&rec.Library); e != nil {
		return e
	}
	var incoming int64
	if e = tx.QueryRow("SELECT coalesce(sum(length(jpeg)),0) FROM restore_files WHERE plan=?", id).Scan(&incoming); e != nil {
		return e
	}
	if e = fitUpload(tx, incoming+int64(len(b)), uploadHighWater); e != nil {
		return e
	}
	if _, e = tx.Exec("INSERT OR IGNORE INTO photos(owner,id,jpeg) SELECT ?,id,jpeg FROM restore_files WHERE plan=?", owner, id); e != nil {
		return e
	}
	if e = updatePhotos(tx, owner, &rec.Library, nil); e != nil {
		return e
	}
	if e = applyGifts(ctx, tx, owner, id); e != nil {
		return e
	}
	if e = rec.persist(tx, owner); e != nil {
		return e
	}
	_, e = tx.Exec("DELETE FROM restore_plans WHERE owner=? AND id=?", owner, id)
	return e
}
