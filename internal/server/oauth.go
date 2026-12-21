package server

import (
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Ulzuhan/oneleft/internal/brand"
)

const (
	readScope     = "library.read"
	writeScope    = "library.read library.write"
	browserClient = "local-catalogue"
	openAIClient  = "chatgpt"
	chatRedirect  = "https://chatgpt.com/connector_platform_oauth_redirect"
)

var pkce = regexp.MustCompile(`^[a-zA-Z0-9_-]{43}$`)
var verifierPattern = regexp.MustCompile(`^[a-zA-Z0-9._~-]{43,128}$`)

func scopeOf(raw string) (string, bool) {
	parts := strings.Fields(raw)
	if len(parts) == 0 || len(parts) == 1 && parts[0] == readScope {
		return readScope, true
	}
	if len(parts) == 2 && slices.Contains(parts, readScope) && slices.Contains(parts, "library.write") {
		return writeScope, true
	}
	return "", false
}
func (s *Server) oauthRoutes() {
	h := s.mux
	origin := s.cfg.Origin
	for _, p := range []string{"/.well-known/oauth-protected-resource/mcp", "/.well-known/oauth-protected-resource"} {
		h.HandleFunc("GET "+p, func(w http.ResponseWriter, r *http.Request) {
			respond(w, 200, m{"resource": origin + "/mcp", "authorization_servers": []string{origin}, "scopes_supported": strings.Fields(writeScope), "bearer_methods_supported": []string{"header"}, "resource_name": brand.Name})
		})
	}
	h.HandleFunc("GET /.well-known/oauth-authorization-server", func(w http.ResponseWriter, r *http.Request) {
		respond(w, 200, m{"issuer": origin, "authorization_endpoint": origin + "/oauth/authorize", "token_endpoint": origin + "/oauth/token", "registration_endpoint": origin + "/oauth/register", "revocation_endpoint": origin + "/oauth/revoke", "response_types_supported": []string{"code"}, "grant_types_supported": []string{"authorization_code", "refresh_token"}, "scopes_supported": strings.Fields(writeScope), "code_challenge_methods_supported": []string{"S256"}, "token_endpoint_auth_methods_supported": []string{"none"}, "authorization_response_iss_parameter_supported": true})
	})
	h.HandleFunc("POST /oauth/register", s.registerClient)
	h.HandleFunc("GET /oauth/authorize", s.authorize)
	h.HandleFunc("POST /oauth/token", s.token)
	h.HandleFunc("POST /oauth/revoke", s.revoke)
	s.private("GET /api/v1/consent/{id}", s.consentInfo)
	s.private("POST /api/v1/consent/{id}", s.decide)
}
func (s *Server) callback() string { return s.cfg.Origin + "/?page=dots&client=local" }
func (s *Server) clientInfo(id string) (name, redirect string) {
	switch id {
	case browserClient:
		return brand.Name, s.callback()
	case openAIClient:
		return "ChatGPT", chatRedirect
	}
	if !strings.HasPrefix(id, "client_") {
		return "", ""
	}
	_ = s.db.QueryRow("SELECT label,redirect FROM clients WHERE id=? AND expires>?", id, now()).Scan(&name, &redirect)
	return
}
func oauthError(w http.ResponseWriter, name string) { respond(w, 400, m{"error": name}) }

const claudeRedirect = "https://claude.ai/api/mcp/auth_callback"

// Public native clients receive their response on the exact loopback
// endpoint they registered. Never trust a caller-provided display name.
func registeredName(raw string) string {
	switch raw {
	case chatRedirect:
		return "ChatGPT"
	case claudeRedirect:
		return "Claude"
	}
	u, e := url.Parse(raw)
	if e != nil || len(raw) > 256 || u.Scheme != "http" || u.User != nil || !among(u.Hostname(), "127.0.0.1", "[::1]", "::1", "localhost") ||
		u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || strings.Contains(raw, "#") || u.RawPath != "" ||
		!strings.HasPrefix(u.Path, "/") || strings.Contains(u.Path, "..") || strings.ContainsAny(u.Path, "\\?#%") || u.String() != raw {
		return ""
	}
	port, e := strconv.Atoi(u.Port())
	if e != nil || port < 1024 || port > 65535 || strconv.Itoa(port) != u.Port() {
		return ""
	}
	return "MCP · " + u.Host
}

// DCR only accepts a previously authorised exact callback. No arbitrary
// redirect hosts, remote metadata fetches or caller-controlled client labels.
func (s *Server) registerClient(w http.ResponseWriter, r *http.Request) {
	if !s.allowed("register", 30) {
		bad(w, errLimit)
		return
	}
	var in struct {
		Redirect []string `json:"redirect_uris"`
		Method   string   `json:"token_endpoint_auth_method"`
		Scope    string   `json:"scope"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil || len(in.Redirect) != 1 || registeredName(in.Redirect[0]) == "" || in.Method != "" && in.Method != "none" {
		oauthError(w, "invalid_redirect_uri")
		return
	}
	scope, ok := scopeOf(in.Scope)
	if !ok {
		oauthError(w, "invalid_scope")
		return
	}
	id := "client_" + randID()
	if _, e := s.db.ExecContext(r.Context(), "INSERT INTO clients VALUES(?,?,?,?)", id, registeredName(in.Redirect[0]), in.Redirect[0], now()+86400*365); e != nil {
		bad(w, e)
		return
	}
	respond(w, 201, m{"client_id": id, "client_name": registeredName(in.Redirect[0]), "client_id_issued_at": now(), "redirect_uris": in.Redirect, "token_endpoint_auth_method": "none", "response_types": []string{"code"}, "grant_types": []string{"authorization_code", "refresh_token"}, "scope": scope})
}
func (s *Server) authorize(w http.ResponseWriter, r *http.Request) {
	q, e := url.ParseQuery(r.URL.RawQuery)
	name, redirect := s.clientInfo(q.Get("client_id"))
	scope, ok := scopeOf(q.Get("scope"))
	if e != nil || !unique(q) || name == "" || !ok || len(q.Get("state")) < 1 || len(q.Get("state")) > 1024 || q.Get("response_type") != "code" || q.Get("redirect_uri") != redirect || q.Get("code_challenge_method") != "S256" || !pkce.MatchString(q.Get("code_challenge")) || q.Get("resource") != s.cfg.Origin+"/mcp" || len(r.URL.RawQuery) > 1800 {
		oauthError(w, "invalid_request")
		return
	}
	u, e := s.identity(r)
	if e == errUnauthorized {
		// Use the regular Account flow, then replay only the validated local route.
		next := "/?authorization=" + url.QueryEscape(q.Encode())
		if len(next) > 2048 {
			oauthError(w, "invalid_request")
			return
		}
		http.Redirect(w, r, "/auth/start?next="+url.QueryEscape(next), 303)
		return
	}
	if e != nil {
		bad(w, e)
		return
	}
	if !s.allowed("authorize:"+u.owner, 40) {
		bad(w, errLimit)
		return
	}
	id := randID()
	_, e = s.db.ExecContext(r.Context(), `INSERT INTO consent(id,owner,client,redirect,scope,resource,state,challenge,expires,session)
 VALUES(?,?,?,?,?,?,?,?,?,?)`, hash(id), u.owner, q.Get("client_id"), redirect, scope, q.Get("resource"), q.Get("state"), q.Get("code_challenge"), now()+600, u.session)
	if e != nil {
		bad(w, e)
		return
	}
	http.Redirect(w, r, "/?consent="+id, 303)
}
func (s *Server) consentInfo(w http.ResponseWriter, r *http.Request, u user) error {
	var client, scope, redirect string
	e := s.db.QueryRowContext(r.Context(), "SELECT client,scope,redirect FROM consent WHERE id=? AND session=? AND owner=? AND expires>? AND code IS NULL", hash(r.PathValue("id")), u.session, u.owner, now()).Scan(&client, &scope, &redirect)
	if e != nil {
		return e
	}
	name, uri := s.clientInfo(client)
	if name == "" || uri != redirect {
		return errForbidden
	}
	respond(w, 200, m{"name": name, "redirect": redirect, "scope": scope, "local": client == browserClient})
	return nil
}
func (s *Server) decide(w http.ResponseWriter, r *http.Request, u user) error {
	var in struct {
		Approve bool `json:"approve"`
		Write   bool `json:"write"`
	}
	if parse(r, &in) != nil {
		return invalid
	}
	var dest string
	id := hash(r.PathValue("id"))
	e := s.transaction(r.Context(), func(tx *sql.Tx) error {
		var redirect, scope, state string
		if e := tx.QueryRow("SELECT redirect,scope,state FROM consent WHERE id=? AND session=? AND owner=? AND expires>? AND code IS NULL", id, u.session, u.owner, now()).Scan(&redirect, &scope, &state); e != nil {
			return e
		}
		loc, e := url.Parse(redirect)
		if e != nil {
			return e
		}
		q := loc.Query()
		q.Set("state", state)
		q.Set("iss", s.cfg.Origin)
		if in.Approve {
			if !in.Write {
				scope = readScope
			}
			code := randID()
			q.Set("code", code)
			if _, e = tx.Exec("UPDATE consent SET scope=?,code=?,expires=? WHERE id=?", scope, hash(code), now()+90, id); e != nil {
				return e
			}
		} else {
			q.Set("error", "access_denied")
			if _, e = tx.Exec("DELETE FROM consent WHERE id=?", id); e != nil {
				return e
			}
		}
		loc.RawQuery = q.Encode()
		dest = loc.String()
		return nil
	})
	if e != nil {
		return e
	}
	respond(w, 200, m{"redirect": dest})
	return nil
}
func form(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") && r.URL.RawQuery == "" && r.ParseForm() == nil && unique(r.PostForm) && r.Header.Get("Authorization") == ""
}
func (s *Server) token(w http.ResponseWriter, r *http.Request) {
	if !s.allowed("exchange", 160) {
		bad(w, errLimit)
		return
	}
	if !form(r) {
		oauthError(w, "invalid_request")
		return
	}
	q := r.PostForm
	client := q.Get("client_id")
	name, redirect := s.clientInfo(client)
	if name == "" || q.Get("resource") != s.cfg.Origin+"/mcp" {
		oauthError(w, "invalid_target")
		return
	}
	var owner, scope, id string
	kind := q.Get("grant_type")
	switch kind {
	case "authorization_code":
		verifier := q.Get("code_verifier")
		if !verifierPattern.MatchString(verifier) || redirect != q.Get("redirect_uri") || q.Get("code") == "" {
			oauthError(w, "invalid_grant")
			return
		}
		var challenge string
		e := s.db.QueryRowContext(r.Context(), `DELETE FROM consent WHERE code=? AND expires>? AND client=? AND redirect=? AND resource=?
    AND EXISTS(SELECT 1 FROM sessions t WHERE t.digest=consent.session AND t.owner=consent.owner AND t.expires>?) RETURNING owner,scope,challenge`,
			hash(q.Get("code")), now(), client, redirect, q.Get("resource"), now()).Scan(&owner, &scope, &challenge)
		if e != nil || subtle.ConstantTimeCompare([]byte(challenge), []byte(hash(verifier))) != 1 {
			oauthError(w, "invalid_grant")
			return
		}
	case "refresh_token":
		if q.Get("refresh_token") == "" || s.db.QueryRowContext(r.Context(), "SELECT id,owner,scope FROM connections WHERE refresh=? AND client=? AND deadline>?", hash(q.Get("refresh_token")), client, now()).Scan(&id, &owner, &scope) != nil {
			oauthError(w, "invalid_grant")
			return
		}
		if q.Has("scope") {
			v, ok := scopeOf(q.Get("scope"))
			if !ok || scope == readScope && v == writeScope {
				oauthError(w, "invalid_scope")
				return
			}
			scope = v
		}
	default:
		oauthError(w, "unsupported_grant_type")
		return
	}
	if e := s.membership(r.Context(), owner); e != nil {
		if e == errTemporary {
			bad(w, e)
		} else {
			oauthError(w, "invalid_grant")
		}
		return
	}
	access, refresh := "kc_at_"+randID(), "kc_rt_"+randID()
	expiry := now() + 3600
	if kind == "authorization_code" {
		id = randID()
		if client == browserClient {
			// The local tester holds an access token in memory only. It never needs a refresh token.
			refresh = ""
		}
		deadline := now() + 30*86400
		var saved any
		if refresh != "" {
			saved = hash(refresh)
		} else {
			deadline = expiry
		}
		e := s.transaction(r.Context(), func(tx *sql.Tx) error {
			if client == browserClient {
				// The local browser is a single test client. Re-authorizing with
				// fewer rights must also invalidate its former write capability.
				if _, e := tx.Exec("DELETE FROM connections WHERE owner=? AND client=?", owner, client); e != nil {
					return e
				}
			}
			_, e := tx.Exec(`INSERT INTO connections(id,owner,label,kind,client,scope,digest,refresh,created,expires,deadline)
   VALUES(?,?,?,'oauth',?,?,?,?,?,?,?)`, id, owner, name, client, scope, hash(access), saved, now(), expiry, deadline)
			return e
		})
		if e != nil {
			bad(w, e)
			return
		}
	} else {
		e := s.transaction(r.Context(), func(tx *sql.Tx) error {
			e := tx.QueryRow("UPDATE connections SET digest=?,refresh=?,scope=?,expires=MIN(deadline,?) WHERE owner=? AND id=? AND refresh=? AND deadline>? RETURNING expires", hash(access), hash(refresh), scope, expiry, owner, id, hash(q.Get("refresh_token")), now()).Scan(&expiry)
			if e == nil && scope == readScope {
				if _, e = tx.Exec("DELETE FROM finding_grants WHERE connection=?", id); e != nil {
					return e
				}
				_, e = tx.Exec("DELETE FROM proposals WHERE connection=? AND status='pending'", id)
			}
			return e
		})
		if e == sql.ErrNoRows {
			oauthError(w, "invalid_grant")
			return
		}
		if e != nil {
			bad(w, e)
			return
		}
	}
	out := m{"access_token": access, "expires_in": max(0, expiry-now()), "scope": scope, "token_type": "Bearer"}
	if refresh != "" {
		out["refresh_token"] = refresh
	}
	if client == browserClient {
		out["connection_id"] = id
	}
	respond(w, 200, out)
}
func (s *Server) revoke(w http.ResponseWriter, r *http.Request) {
	if !form(r) || r.PostForm.Get("token") == "" || r.PostForm.Get("client_id") == "" {
		oauthError(w, "invalid_request")
		return
	}
	k := hash(r.PostForm.Get("token"))
	if _, e := s.db.ExecContext(r.Context(), "DELETE FROM connections WHERE client=? AND kind='oauth' AND (digest=? OR refresh=?)", r.PostForm.Get("client_id"), k, k); e != nil {
		bad(w, e)
		return
	}
	w.WriteHeader(200)
}
