package server

import (
	"context"
	"database/sql"
	"encoding/base64"
	"net/http"
	"strings"

	"github.com/Ulzuhan/oneleft/internal/library"
)

const igdbPath = "/api/v1/covers/igdb/"

// Only callers holding the actual bytes of a server-fetched provider image
// can mark it as catalogue art. Never read a personal JPEG to make public art.
type providerArt struct {
	image string
	jpeg  []byte
}

func (s *Server) fetchArt(ctx context.Context, owner, image string) (providerArt, error) {
	raw, err := s.igdbJPEG(ctx, owner, image)
	if err != nil {
		return providerArt{}, err
	}
	release, err := s.pictureSlot(ctx)
	if err != nil {
		return providerArt{}, err
	}
	defer release()
	_, jpeg, err := toJPEG("data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(raw))
	return providerArt{image, jpeg}, err
}
func storeArt(tx *sql.Tx, owner string, images []providerArt) error {
	for _, a := range images {
		if !igdbImage.MatchString(a.image) || len(a.jpeg) == 0 {
			return invalid
		}
		if e := fitUpload(tx, int64(len(a.jpeg)), uploadHighWater); e != nil {
			return e
		}
		_, e := tx.Exec("INSERT INTO igdb_art(owner,photo,image,token,jpeg) VALUES(?,?,?,?,?) ON CONFLICT(owner,photo) DO NOTHING", owner, photoID(a.jpeg), a.image, randID(), a.jpeg)
		if e != nil {
			return e
		}
	}
	return nil
}

type artwork map[string]string

func artworkFor(tx interface {
	Query(string, ...any) (*sql.Rows, error)
}, owner, audience string) (artwork, error) {
	if audience != "public" {
		return nil, nil
	}
	rows, err := tx.Query("SELECT photo,token FROM igdb_art WHERE owner=?", owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := artwork{}
	for rows.Next() {
		var photo, token string
		if err = rows.Scan(&photo, &token); err != nil {
			return nil, err
		}
		out["/api/v1/photos/"+photo] = token
	}
	return out, rows.Err()
}

func (a artwork) forGame(g *library.Game) string {
	if g.ArtChosen {
		return ""
	}
	return a[g.Cover]
}

// The random artwork token is not a private photo id. A visitor needs an
// active publication referencing the token. Only the owner may preview it.
func (s *Server) publicArt(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	token := r.PathValue("token")
	if !giftID.MatchString(token) || len(token) != 43 {
		bad(w, errNotFound)
		return
	}
	var owner string
	var visible bool
	var data []byte
	err := s.db.QueryRowContext(ctx, `SELECT a.owner,a.jpeg,
 EXISTS(SELECT 1 FROM showcases p WHERE p.owner=a.owner AND p.audience='public'
 AND (p.expires=0 OR p.expires>?) AND instr(CAST(p.snapshot AS TEXT),?)>0)
 OR EXISTS(SELECT 1 FROM shares p WHERE p.owner=a.owner AND p.audience='public'
 AND instr(CAST(p.snapshot AS TEXT),?)>0)
 FROM igdb_art a JOIN owners o ON o.owner=a.owner WHERE a.token=? AND length(o.authorization)>0`, now(), posterField(token), posterField(token), token).Scan(&owner, &data, &visible)
	if err != nil {
		bad(w, err)
		return
	}
	if !visible {
		u, e := s.identity(r)
		if e != nil || u.owner != owner {
			bad(w, errNotFound)
			return
		}
	} else if e := s.membership(ctx, owner); e != nil {
		if e == errTemporary {
			bad(w, e)
		} else {
			bad(w, errNotFound)
		}
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	_, _ = w.Write(data)
}
func posterField(token string) string { return `"poster":"` + token + `"` }

func artworkTotals(view showcase) (int, int) {
	covers := map[string]bool{}
	titles := map[string]bool{}
	add := func(title string, cover bool) {
		key := library.Normalize(title)
		if strings.TrimSpace(key) == "" {
			key = title
		}
		titles[key] = true
		if cover {
			covers[key] = true
		}
	}
	for _, g := range view.Owned {
		add(g.Title, g.Poster != "")
	}
	for _, w := range view.Wishes {
		add(w.Title, w.Poster != "")
	}
	return len(titles), len(covers)
}
