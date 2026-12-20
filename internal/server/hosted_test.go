package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestHostedOfflineBoot(t *testing.T) {
	ctx := context.Background()
	cfg := Config{Origin: "https://games.example.org", Account: "https://account.example.org", Issuer: "https://id.example.org/auth/v1", Group: "oneleft", ClientID: "id", ClientSecret: "secret", Key: strings.Repeat("12", 32), DB: filepath.Join(t.TempDir(), "games.db")}
	for i := 0; i < 2; i++ {
		srv, err := New(ctx, cfg, fstest.MapFS{"index.html": {Data: []byte("OneLeft")}, "steam-example.json": {Data: []byte("unused")}})
		if err != nil {
			t.Fatal(err)
		}
		for path, status := range map[string]int{"/": 200, "/healthz": 200, "/api/v1/session": 200, "/api/v1/library": 401, "/api/v1/directory": 200, "/steam-example.json": 404, "/?sso=1": 303, "/.well-known/oauth-protected-resource/mcp": 200} {
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, httptest.NewRequest("GET", cfg.Origin+path, nil))
			if rec.Code != status || rec.Header().Get("Strict-Transport-Security") == "" || rec.Header().Get("X-Frame-Options") != "DENY" {
				t.Errorf("hosted %s %d", path, rec.Code)
			}
			if path == "/api/v1/session" && !strings.Contains(rec.Body.String(), `"signedIn":false`) {
				t.Error("anonymous session")
			}
			if path == "/?sso=1" && rec.Header().Get("Location") != "/auth/start" {
				t.Error("Account entry point")
			}
		}
		var n int
		if e := srv.db.QueryRow("SELECT count(*) FROM owners").Scan(&n); e != nil || n != 0 {
			t.Error("unexpected initial library")
		}
		rec := httptest.NewRecorder()
		srv.setCookie(rec, "session", randID(), 120)
		c := rec.Result().Cookies()[0]
		if !c.HttpOnly || !c.Secure || c.Name != "__Host-kcl_session" || c.Domain != "" || c.Path != "/" || c.SameSite != http.SameSiteLaxMode {
			t.Error("cookie scope")
		}
		if err := srv.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
