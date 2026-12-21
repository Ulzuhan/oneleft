package server

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/jpeg"
	_ "image/png"
	"net/http"
	"strings"

	"github.com/Ulzuhan/oneleft/internal/catalog"
	"github.com/Ulzuhan/oneleft/internal/library"
	_ "golang.org/x/image/webp"
)

type rower interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}
type record struct {
	originalWishes []int
	Search         map[int][]string `json:"search,omitempty"`
	library.Library
	Version int             `json:"version"`
	Rewards []library.Badge `json:"rewards"`
	Links   []link          `json:"links"`
}

func load(ctx context.Context, db rower, owner string) (record, error) {
	var data, extension []byte
	var rec record
	if err := db.QueryRowContext(ctx, `SELECT version,collection,details FROM owners LEFT JOIN collection_extension USING(owner) WHERE owner=?`, owner).Scan(&rec.Version, &data, &extension); err != nil {
		return rec, err
	}
	if err := json.Unmarshal(data, &rec.Library); err != nil {
		return rec, err
	}
	if err := rec.restoreDetails(extension); err != nil {
		return rec, err
	}
	if len(extension) == 0 && rec.Version > 1 {
		rec.PreviousGoals()
	}
	rec.Catalog()
	rec.originalWishes = append([]int(nil), rec.Wish...)
	return rec, nil
}
func (rec *record) persist(tx *sql.Tx, owner string) error {
	if err := rec.Validate(); err != nil {
		return err
	}
	if err := rec.keepWishes(tx, owner); err != nil {
		return err
	}
	rec.recordMilestones()
	b, extras := rec.compatible()
	if len(b)+len(extras) > 24<<20 {
		return errLimit
	}
	result, e := tx.Exec("UPDATE owners SET version=version+1,collection=? WHERE owner=? AND version=?", b, owner, rec.Version)
	if e != nil {
		return e
	}
	if n, _ := result.RowsAffected(); n != 1 {
		return conflict
	}
	if _, e = tx.Exec("INSERT INTO collection_extension(owner,details) VALUES(?,?) ON CONFLICT(owner) DO UPDATE SET details=excluded.details", owner, extras); e != nil {
		return e
	}
	rec.Version++
	return nil
}
func (s *Server) libraryRoutes() {
	s.private("GET /api/v1/library", s.fetch)
	s.private("GET /api/v1/history", s.history)
	s.private("POST /api/v1/history/{id}/undo", s.undo)
	s.private("POST /api/v1/catalogue", s.catalogue)
	s.private("POST /api/v1/changes", s.change)
	s.private("POST /api/v1/copies/move", s.moveCopy)
	s.private("POST /api/v1/games/merge", s.merge)
	s.private("GET /api/v1/photos/{id}", s.photo)
}
func compressed(w http.ResponseWriter, r *http.Request, v any) {
	if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		respond(w, 200, v)
		return
	}
	w.Header().Set("Vary", "Accept-Encoding")
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Encoding", "gzip")
	z, _ := gzip.NewWriterLevel(w, gzip.BestSpeed)
	_, _ = z.Write(encoded(v))
	_ = z.Close()
}
func (s *Server) fetch(w http.ResponseWriter, r *http.Request, u user) error {
	ctx := r.Context()
	rec, err := load(ctx, s.db, u.owner)
	if err != nil {
		return err
	}
	rec.Rewards = rec.Goals()
	rec.Links, err = s.links(ctx, u.owner)
	if err != nil {
		return err
	}
	rec.Search = make(map[int][]string)
	for _, g := range rec.Games {
		if a := catalog.Aliases(g.Source); len(a) > 1 || len(a) == 1 && a[0] != g.Name {
			rec.Search[g.ID] = a
		}
	}
	compressed(w, r, rec)
	return nil
}
func (s *Server) change(w http.ResponseWriter, r *http.Request, u user) error {
	var input library.Change
	if err := parse(r, &input); err != nil {
		return err
	}
	photos := map[string][]byte{}
	var art []providerArt
	stage := func(field *string) error {
		if !strings.HasPrefix(*field, "data:") {
			return nil
		}
		if len(photos) >= 3 {
			return errLimit
		}
		slot, e := s.pictureSlot(r.Context())
		if e != nil {
			return e
		}
		defer slot()
		id, b, e := toJPEG(*field)
		if e != nil {
			return e
		}
		photos[id] = b
		*field = "/api/v1/photos/" + id
		return nil
	}
	for i := range input.Games {
		g := &input.Games[i]
		if image, ok := strings.CutPrefix(g.Cover, igdbPath); ok {
			if len(art) >= 3 || len(photos) >= 3 || g.ArtChosen {
				return invalid
			}
			cover, e := s.fetchArt(r.Context(), u.owner, image)
			if e != nil {
				return e
			}
			k := photoID(cover.jpeg)
			photos[k] = cover.jpeg
			g.Cover = "/api/v1/photos/" + k
			art = append(art, cover)
		} else if e := stage(&input.Games[i].Cover); e != nil {
			return e
		}
		for j := range input.Games[i].Copies {
			if e := stage(&input.Games[i].Copies[j].Photo); e != nil {
				return e
			}
		}
	}
	ctx := r.Context()
	var output m
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		rec, e := load(ctx, tx, u.owner)
		if e != nil {
			return e
		}
		if rec.Version != input.Version {
			return conflict
		}
		prev := rec.Lists
		single := reversibleCorrection(&rec.Library, input)
		changedCovers := coverChanges(&rec.Library, input)
		if input.Remember {
			if input.Lists != nil || input.Pins != nil || input.Focus != nil || input.Bio != nil || input.Visible != nil || input.Alias != nil || input.Wish != nil || len(photos) > 0 {
				return invalid
			}
			if e = applyBulkEdits(ctx, tx, u.owner, &rec, input.Games); e != nil {
				return e
			}
		} else if e = rec.Apply(input); e != nil {
			return e
		}
		if len(changedCovers) > 0 {
			if _, e = rememberCovers(ctx, tx, u.owner, &rec, changedCovers); e != nil {
				return e
			}
		}
		if single != 0 {
			if _, e := rememberChanges(ctx, tx, u.owner, "copy", &rec, map[int][]string{single: nil}); e != nil {
				return e
			}
		}
		if input.Lists != nil {
			for _, v := range prev {
				if _, ok := rec.Titles(v.ID); !ok {
					if _, e = tx.Exec("DELETE FROM shares WHERE owner=? AND scope=?", u.owner, v.ID); e != nil {
						return e
					}
				}
			}
		}
		if e = updatePhotos(tx, u.owner, &rec.Library, photos); e != nil {
			return e
		}
		if e = storeArt(tx, u.owner, art); e != nil {
			return e
		}
		if e = rec.persist(tx, u.owner); e != nil {
			return e
		}
		changed := []library.Game{}
		for i := range input.Games {
			changed = append(changed, *rec.Find(input.Games[i].ID))
		}
		output = m{"version": rec.Version, "games": changed, "visibleBadges": rec.Visible, "rewards": rec.Goals(), "milestones": rec.Milestones}
		return nil
	})
	if err != nil {
		return err
	}
	respond(w, 200, output)
	return nil
}
func toJPEG(raw string) (string, []byte, error) {
	prefix, body, ok := strings.Cut(raw, ",")
	if !ok || (prefix != "data:image/jpeg;base64" && prefix != "data:image/png;base64" && prefix != "data:image/webp;base64") || len(body) > 670000 {
		return "", nil, invalid
	}
	b, e := base64.StdEncoding.DecodeString(body)
	if e != nil || len(b) > 500000 {
		return "", nil, invalid
	}
	config, f, e := image.DecodeConfig(bytes.NewReader(b))
	if e != nil || config.Width < 1 || config.Height < 1 || config.Width > 6000 || config.Height > 6000 || config.Width*config.Height > 10_000_000 || prefix != "data:image/"+f+";base64" {
		return "", nil, invalid
	}
	im, _, e := image.Decode(bytes.NewReader(b))
	if e != nil {
		return "", nil, invalid
	}
	var out bytes.Buffer
	if jpeg.Encode(&out, im, &jpeg.Options{Quality: 85}) != nil || out.Len() > 2<<20 {
		return "", nil, invalid
	}
	id := sha256.Sum256(out.Bytes())
	return hex.EncodeToString(id[:]), out.Bytes(), nil
}
func updatePhotos(tx *sql.Tx, owner string, l *library.Library, add map[string][]byte) error {
	used := map[string]bool{}
	for i := range l.Games {
		if cover := l.Games[i].Cover; cover != "" {
			used[strings.TrimPrefix(cover, "/api/v1/photos/")] = true
		}
		for _, c := range l.Games[i].Copies {
			if c.Photo != "" {
				used[strings.TrimPrefix(c.Photo, "/api/v1/photos/")] = true
			}
		}
	}
	if len(used) > 2048 {
		return errCapacity
	}
	if len(add) > 0 {
		var bytes int64
		for _, v := range add {
			bytes += int64(len(v))
		}
		if e := fitUpload(tx, bytes, uploadHighWater); e != nil {
			return e
		}
	}
	for id, b := range add {
		if _, e := tx.Exec("INSERT OR IGNORE INTO photos VALUES(?,?,?)", owner, id, b); e != nil {
			return e
		}
	}
	rows, e := tx.Query("SELECT id FROM photos WHERE owner=?", owner)
	if e != nil {
		return e
	}
	var removed []string
	for rows.Next() {
		var k string
		if e := rows.Scan(&k); e != nil {
			rows.Close()
			return e
		}
		if !used[k] {
			removed = append(removed, k)
		}
		delete(used, k)
	}
	rows.Close()
	if e := rows.Err(); e != nil {
		return e
	}
	if len(used) > 0 {
		return invalid
	}
	for _, k := range removed {
		if _, e := tx.Exec("DELETE FROM photos WHERE owner=? AND id=?", owner, k); e != nil {
			return e
		}
	}
	return nil
}
func (s *Server) photo(w http.ResponseWriter, r *http.Request, u user) error {
	var b []byte
	if err := s.db.QueryRowContext(r.Context(), "SELECT jpeg FROM photos WHERE id=? AND owner=?", r.PathValue("id"), u.owner).Scan(&b); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "image/jpeg")
	_, _ = w.Write(b)
	return nil
}
func (s *Server) moveCopy(w http.ResponseWriter, r *http.Request, u user) error {
	var in struct {
		Version int    `json:"version"`
		From    int    `json:"from"`
		CopyID  string `json:"copyId"`
		To      int    `json:"to"`
		Title   string `json:"title"`
	}
	if parse(r, &in) != nil {
		return invalid
	}
	ctx := r.Context()
	var id int
	e := s.transaction(ctx, func(tx *sql.Tx) error {
		return moveGame(ctx, tx, u.owner, in.Version, in.From, in.CopyID, in.To, in.Title, &id)
	})
	if e != nil {
		return e
	}
	respond(w, 200, m{"id": id})
	return nil
}

func moveGame(ctx context.Context, tx *sql.Tx, owner string, version, from int, copyID string, to int, title string, result *int) error {
	rec, e := load(ctx, tx, owner)
	if e != nil {
		return e
	}
	if rec.Version != version {
		return conflict
	}
	id, e := rec.Reassign(from, copyID, to, title)
	if e != nil {
		return e
	}
	if _, e = rememberChanges(ctx, tx, owner, "move", &rec, map[int][]string{from: nil, id: nil}); e != nil {
		return e
	}
	*result = id
	return rec.persist(tx, owner)
}
