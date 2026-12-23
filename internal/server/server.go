package server

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	_ "modernc.org/sqlite"

	"github.com/Ulzuhan/oneleft/internal/library"
)

//go:embed schema.sql
var schema string

type Config struct {
	SteamKey, IGDBClient, IGDBSecret                                string `json:"-"`
	BuildVersion                                                    string `json:"-"`
	Origin, Account, Issuer, ClientID, ClientSecret, Key, Group, DB string
}
type Server struct {
	exportMu      sync.Mutex
	pictureSlots  chan struct{}
	providerLock  sync.Mutex
	igdbSlots     chan struct{}
	igdbToken     string
	igdbUntil     int64
	igdbNext      time.Time
	cfg           Config
	db            *sql.DB
	mux           *http.ServeMux
	sealed        cipher.AEAD
	discoveryMu   sync.Mutex
	nextDiscovery time.Time
	provider      *oidc.Provider
	login         oauth2.Config
	client        *http.Client
	recheck       [32]sync.Mutex
	limitMu       sync.Mutex
	limited       map[string]window
}
type window struct {
	start int64
	n     int
}
type m = map[string]any
type user struct{ owner, session, csrf string }
type request func(http.ResponseWriter, *http.Request, user) error

var (
	errUnauthorized = errors.New("unauthorized")
	errForbidden    = errors.New("forbidden")
	errNotFound     = errors.New("not_found")
	errLimit        = errors.New("too_many")
	errTemporary    = errors.New("unavailable")
	invalid         = library.ErrInvalid
	conflict        = library.ErrConflict
)

func now() int64 { return time.Now().Unix() }
func randID() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}
func hash(s string) string {
	b := sha256.Sum256([]byte(s))
	return base64.RawURLEncoding.EncodeToString(b[:])
}
func encoded(v any) []byte {
	b, e := json.Marshal(v)
	if e != nil {
		panic(e)
	}
	return b
}
func respond(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(encoded(v))
}
func bad(w http.ResponseWriter, e error) {
	for _, p := range []struct {
		err    error
		status int
	}{{invalid, 400}, {errUnauthorized, 401}, {errForbidden, 403}, {errNotFound, 404}, {conflict, 409}, {errLimit, 429}, {errCapacity, 507}, {errTemporary, 503}} {
		if errors.Is(e, p.err) {
			respond(w, p.status, m{"error": p.err.Error()})
			return
		}
	}
	if errors.Is(e, sql.ErrNoRows) {
		respond(w, 404, m{"error": "not_found"})
		return
	}
	// A client can navigate away while SQLite is reading the session or the library.
	if errors.Is(e, context.Canceled) {
		w.WriteHeader(499) // Client closed request
		return
	}
	if errors.Is(e, context.DeadlineExceeded) {
		respond(w, http.StatusGatewayTimeout, m{"error": "timeout"})
		return
	}
	log.Printf("request failed (%T)", e)
	respond(w, 500, m{"error": "failed"})
}
func parse(r *http.Request, v any) error {
	if strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0]) != "application/json" {
		return invalid
	}
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if d.Decode(v) != nil || d.Decode(new(any)) != io.EOF {
		return invalid
	}
	return nil
}
func (s *Server) allowed(key string, max int) bool {
	s.limitMu.Lock()
	defer s.limitMu.Unlock()
	t := now()
	v := s.limited[key]
	if v.start+60 <= t {
		v = window{start: t}
	}
	if v.n >= max {
		return false
	}
	v.n++
	s.limited[key] = v
	return true
}
func (s *Server) Sweep(ctx context.Context) {
	for _, stmt := range []string{
		`DELETE FROM igdb_art WHERE
 NOT EXISTS(SELECT 1 FROM photos p WHERE p.owner=igdb_art.owner AND p.id=igdb_art.photo)
 AND NOT EXISTS(SELECT 1 FROM assistant_history h JOIN cover_history c ON h.id=c.history WHERE h.owner=igdb_art.owner AND h.expires>? AND c.photo=igdb_art.photo)
 AND NOT EXISTS(SELECT 1 FROM showcases b WHERE b.owner=igdb_art.owner AND instr(CAST(b.snapshot AS TEXT),igdb_art.token)>0)
 AND NOT EXISTS(SELECT 1 FROM shares b WHERE b.owner=igdb_art.owner AND instr(CAST(b.snapshot AS TEXT),igdb_art.token)>0)`,
		"DELETE FROM assistant_images WHERE expires<=?", "DELETE FROM assistant_files WHERE expires<=?",
		"UPDATE assistant_tasks SET status='expired',payload=NULL WHERE status='pending' AND expires<=?",
		"DELETE FROM assistant_tasks WHERE expires+604800<=?",
		"DELETE FROM gift_holds WHERE expires<=?", "DELETE FROM showcases WHERE expires>0 AND expires<=?",
		"DELETE FROM showcase_previews WHERE expires<=?", "DELETE FROM gift_receipts WHERE expires<=?", "DELETE FROM gift_reports WHERE stamp+7776000<=?",
		"DELETE FROM restore_plans WHERE expires<=?", "DELETE FROM shelf_drafts WHERE expires<=?", "DELETE FROM shelf_history WHERE expires<=?", "DELETE FROM assistant_history WHERE expires<=?", "DELETE FROM sessions WHERE expires<=?", "DELETE FROM logins WHERE expires<=?", "DELETE FROM clients WHERE expires<=?",
		"DELETE FROM consent WHERE expires<=?", "DELETE FROM imports WHERE expires<=?", "DELETE FROM proposals WHERE expires<=? AND id NOT IN(SELECT id FROM shelf_drafts)",
		"DELETE FROM connections WHERE deadline<=?", "DELETE FROM activity WHERE stamp + 2592000 <=?", "DELETE FROM assistant_activity WHERE stamp + 2592000 <=?",
	} {
		_, _ = s.db.ExecContext(ctx, stmt, now())
	}
	s.limitMu.Lock()
	defer s.limitMu.Unlock()
	for k, v := range s.limited {
		if v.start+60 <= now() {
			delete(s.limited, k)
		}
	}
}
func (s *Server) Close() error { return s.db.Close() }
func New(ctx context.Context, c Config, public fs.FS) (*Server, error) {
	key, err := hex.DecodeString(c.Key)
	if err != nil || len(key) != 32 || c.ClientID == "" || c.ClientSecret == "" || c.Group == "" || c.DB == "" {
		return nil, errors.New("incomplete config")
	}
	for _, u := range []string{c.Origin, c.Account, c.Issuer} {
		p, e := url.Parse(u)
		if e != nil || p.User != nil || p.Host == "" || p.Scheme+"://"+p.Host+p.Path != u || strings.HasSuffix(u, "/") || p.Path != "" && u != c.Issuer || p.Scheme != "https" && (p.Scheme != "http" || p.Hostname() != "127.0.0.1") {
			return nil, errors.New("invalid origin")
		}
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	box, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}
	s := &Server{igdbSlots: make(chan struct{}, 6), pictureSlots: make(chan struct{}, 2), cfg: c, mux: http.NewServeMux(), sealed: box, client: providerClient(), limited: make(map[string]window)}
	db, e := sql.Open("sqlite", c.DB)
	if e != nil {
		return nil, e
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	s.db = db
	var version int
	if e = db.QueryRow("PRAGMA user_version").Scan(&version); e != nil || version > 2 {
		db.Close()
		return nil, errors.New("incompatible database")
	}
	if _, e = db.Exec(schema); e != nil {
		db.Close()
		return nil, e
	}
	s.Sweep(ctx)
	s.routes(public)
	return s, nil
}
func (s *Server) local() bool { return strings.HasPrefix(s.cfg.Origin, "http://127.0.0.1:") }
func (s *Server) routes(files fs.FS) {
	h := s.mux
	h.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if s.db.PingContext(r.Context()) != nil {
			bad(w, errTemporary)
			return
		}
		respond(w, 200, m{"ok": true})
	})
	h.HandleFunc("GET /auth/start", s.authStart)
	h.HandleFunc("GET /auth/callback", s.authFinish)
	h.HandleFunc("GET /api/v1/session", s.session)
	s.private("POST /auth/logout", s.logout)
	s.libraryRoutes()
	s.archiveRoutes()
	s.shareRoutes()
	s.giftRoutes()
	s.steamRoutes()
	s.private("POST /api/v1/covers/search", s.coverSearch)
	s.private("GET /api/v1/covers/igdb/{id}", s.coverFile)
	s.mux.HandleFunc("GET /api/v1/artwork/{token}", s.publicArt)
	s.connectorRoutes()
	h.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" && r.Method != "HEAD" {
			http.NotFound(w, r)
			return
		}
		p := strings.TrimPrefix(r.URL.Path, "/")
		if p == "" {
			if r.Method == "GET" && r.URL.Query().Get("sso") == "1" {
				http.Redirect(w, r, "/auth/start", http.StatusSeeOther)
				return
			}
			p = "index.html"
		}
		if !(fs.ValidPath(p) && publicFile.MatchString(p)) {
			http.NotFound(w, r)
			return
		}
		f, e := fs.ReadFile(files, p)
		if e != nil {
			http.NotFound(w, r)
			return
		}
		if strings.HasPrefix(p, "fonts/") || strings.HasPrefix(p, "art/") {
			w.Header().Set("Cache-Control", "private, max-age=86400")
		}
		http.ServeContent(w, r, p, time.Time{}, bytes.NewReader(f))
	})
}

var publicFile = regexp.MustCompile(`^(index\.html|app\.js|app\.css|preferences\.js|favicon\.svg|(?:art|fonts|kc)/[a-zA-Z0-9_.-]+\.(?:webp|jpg|woff2|png|svg))$`)

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "private, no-store")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	if !s.local() {
		h.Set("Strict-Transport-Security", "max-age=31536000")
	}
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; img-src 'self' data: blob:; object-src 'none'; style-src 'self' 'unsafe-inline'; base-uri 'none'; form-action 'self'; connect-src 'self'; frame-ancestors 'none'")
	origin := r.Header.Get("Origin")
	if !strings.HasSuffix(s.cfg.Origin, "://"+r.Host) || origin != "" && origin != s.cfg.Origin {
		bad(w, errForbidden)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		limit := int64(1 << 20)
		if r.URL.Path == "/api/v1/steam/preview" {
			limit = 12 << 20
		}
		if strings.HasPrefix(r.URL.Path, "/api/v1/archive/") {
			limit = 2 << 20
		}
		if r.URL.Path == "/api/v1/archive/preview" {
			limit = 34 << 20
		}
		if r.URL.Path == "/api/v1/changes" {
			limit = 3 << 20
		}
		r.Body = http.MaxBytesReader(w, r.Body, limit)
	}
	s.mux.ServeHTTP(w, r)
}
func (s *Server) private(pattern string, f request) {
	s.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		u, e := s.identity(r)
		if e == nil && r.Method != "GET" && r.Method != "HEAD" {
			if r.Header.Get("Origin") != s.cfg.Origin || r.Header.Get("X-Kai-Session") != u.csrf {
				e = errForbidden
			}
		}
		if e == nil && pattern == "POST /api/v1/archive/{id}/photo/{file}" {
			if !s.allowed("photo-restore:"+u.owner, 2048) {
				e = errLimit
			}
		} else if e == nil && !s.allowed("web:"+u.owner, 600) {
			e = errLimit
		}
		if e == nil {
			e = f(w, r, u)
		}
		if e != nil {
			bad(w, e)
		}
	})
}
func (s *Server) transaction(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, e := s.db.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = fn(tx); e != nil {
		return e
	}
	return tx.Commit()
}
