package server

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/Ulzuhan/oneleft/internal/library"
	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

func (s *Server) discover(ctx context.Context) error {
	// Booting the application must not depend on its reverse proxy already
	// being available. Publish the verified provider once and retry outages.
	s.discoveryMu.Lock()
	defer s.discoveryMu.Unlock()
	if s.provider != nil {
		return nil
	}
	if time.Now().Before(s.nextDiscovery) {
		return errTemporary
	}
	s.nextDiscovery = time.Now().Add(10 * time.Second)
	p, err := oidc.NewProvider(oidc.ClientContext(ctx, s.client), s.cfg.Issuer)
	if err != nil {
		return err
	}
	var extra struct {
		Keys string `json:"jwks_uri"`
	}
	if p.Claims(&extra) != nil {
		return invalid
	}
	ep := p.Endpoint()
	for _, endpoint := range []string{ep.AuthURL, ep.TokenURL, p.UserInfoEndpoint(), extra.Keys} {
		if !strings.HasPrefix(endpoint, s.cfg.Issuer+"/") {
			return invalid
		}
	}
	ep.AuthStyle = oauth2.AuthStyleInParams
	s.provider = p
	s.login = oauth2.Config{ClientID: s.cfg.ClientID, ClientSecret: s.cfg.ClientSecret, Endpoint: ep, RedirectURL: s.cfg.Origin + "/auth/callback", Scopes: []string{oidc.ScopeOpenID}}
	return nil
}
func (s *Server) cookieName(name string) string {
	if s.local() {
		return "kcl_" + name
	}
	return "__Host-kcl_" + name
}
func (s *Server) setCookie(w http.ResponseWriter, name, v string, age int) {
	http.SetCookie(w, &http.Cookie{Name: s.cookieName(name), Value: v, Path: "/", MaxAge: age, HttpOnly: true, Secure: !s.local(), SameSite: http.SameSiteLaxMode})
}
func (s *Server) readCookie(r *http.Request, name string) string {
	vals := r.CookiesNamed(s.cookieName(name))
	if len(vals) != 1 || len(vals[0].Value) != 43 {
		return ""
	}
	return vals[0].Value
}
func target(raw string) string {
	if raw == "" || len(raw) > 2048 {
		return "/"
	}
	u, e := url.ParseRequestURI(raw)
	if e != nil || u.IsAbs() || u.Host != "" || u.Path != "/" || !strings.HasPrefix(raw, "/?") {
		return "/"
	}
	return "/?" + u.Query().Encode()
}
func unique(q url.Values) bool {
	for _, vs := range q {
		if len(vs) != 1 {
			return false
		}
	}
	return true
}
func (s *Server) authStart(w http.ResponseWriter, r *http.Request) {
	if !s.allowed("login", 100) {
		bad(w, errLimit)
		return
	}
	if s.discover(r.Context()) != nil {
		bad(w, errTemporary)
		return
	}
	state, browser, verifier, nonce := randID(), randID(), oauth2.GenerateVerifier(), randID()
	_, err := s.db.ExecContext(r.Context(), "INSERT INTO logins VALUES(?,?,?,?,?,?)", hash(state), hash(browser), verifier, nonce, target(r.URL.Query().Get("next")), now()+600)
	if err != nil {
		bad(w, err)
		return
	}
	s.setCookie(w, "start", browser, 600)
	// Only the loopback lab needs a separate, short-lived preference bridge.
	// KaiCorp Account already handles its suite preferences on registered hosts.
	if s.local() {
		u, _ := url.Parse(target(r.URL.Query().Get("next")))
		lang, theme := u.Query().Get("lang"), u.Query().Get("theme")
		if slices.Contains([]string{"en", "es", "de", "fr"}, lang) && (theme == "light" || theme == "dark") {
			s.setCookie(w, "appearance", lang+"-"+theme, 120)
		}
	}
	http.Redirect(w, r, s.login.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier)), http.StatusSeeOther)
}
func (s *Server) verify(ctx context.Context, raw, client string) (*oidc.IDToken, error) {
	if raw == "" || len(raw) > 32768 {
		return nil, errForbidden
	}
	t, e := s.provider.Verifier(&oidc.Config{ClientID: client, SupportedSigningAlgs: []string{oidc.ES256, oidc.RS256}}).Verify(ctx, raw)
	if e != nil || t.Subject == "" || len(t.Subject) > 512 || t.IssuedAt.IsZero() || t.IssuedAt.After(time.Now().Add(time.Minute)) || len(t.Audience) != 1 {
		return nil, errForbidden
	}
	return t, nil
}
func (s *Server) verifiedAccess(ctx context.Context, subject string, tok *oauth2.Token) error {
	at, e := s.verify(ctx, tok.AccessToken, "authenticated")
	if e != nil || at.Subject != subject {
		return errForbidden
	}
	var c struct {
		Client string   `json:"client_id"`
		Groups []string `json:"groups"`
	}
	if at.Claims(&c) != nil || c.Client != s.cfg.ClientID || !slices.Contains(c.Groups, s.cfg.Group) {
		return errForbidden
	}
	info, e := s.provider.UserInfo(ctx, oauth2.StaticTokenSource(tok))
	if e != nil {
		return errTemporary
	}
	if info.Subject != subject {
		return errForbidden
	}
	return nil
}
func (s *Server) authFinish(w http.ResponseWriter, r *http.Request) {
	q, e := url.ParseQuery(r.URL.RawQuery)
	browser := s.readCookie(r, "start")
	if e != nil || !unique(q) || browser == "" || q.Get("state") == "" || q.Has("iss") && q.Get("iss") != s.cfg.Issuer {
		bad(w, errForbidden)
		return
	}
	if s.discover(r.Context()) != nil {
		bad(w, errTemporary)
		return
	}
	ctx := oidc.ClientContext(r.Context(), s.client)
	var verifier, nonce, next string
	e = s.db.QueryRowContext(ctx, "DELETE FROM logins WHERE state=? AND browser=? AND expires>? RETURNING verifier,nonce,target", hash(q.Get("state")), hash(browser), now()).Scan(&verifier, &nonce, &next)
	if e != nil {
		bad(w, errForbidden)
		return
	}
	s.setCookie(w, "start", "", -1)
	if s.local() {
		s.setCookie(w, "appearance", "", -1)
	}
	fail := func(c string) { http.Redirect(w, r, "/?authError="+c, http.StatusSeeOther) }
	code := q.Get("code")
	if q.Get("error") != "" || code == "" || len(code) > 2048 {
		fail("denied")
		return
	}
	tok, e := s.login.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if e != nil || tok.RefreshToken == "" {
		fail("exchange")
		return
	}
	raw, _ := tok.Extra("id_token").(string)
	id, e := s.verify(ctx, raw, s.cfg.ClientID)
	if e != nil || id.Nonce != nonce || id.AccessTokenHash != "" && id.VerifyAccessToken(tok.AccessToken) != nil {
		fail("identity")
		return
	}
	var c struct {
		Party string `json:"azp"`
	}
	if id.Claims(&c) != nil || c.Party != "" && c.Party != s.cfg.ClientID {
		fail("identity")
		return
	}
	if e = s.verifiedAccess(ctx, id.Subject, tok); e != nil {
		fail("membership")
		return
	}
	sid := randID()
	old := hash(s.readCookie(r, "session"))
	auth := s.sealed.Seal(nil, nil, []byte(tok.RefreshToken), []byte(id.Subject))
	e = s.transaction(ctx, func(tx *sql.Tx) error {
		// A successful reauthentication replaces the membership proof but never the collection.
		result, e := tx.Exec("UPDATE owners SET authorization=?,checked=? WHERE owner=?", auth, now(), id.Subject)
		if e != nil {
			return e
		}
		if n, _ := result.RowsAffected(); n == 0 {
			l := library.New("Player " + hash(id.Subject)[:5])
			if _, e = tx.Exec("INSERT INTO owners(owner,collection,authorization,checked) VALUES(?,?,?,?)", id.Subject, encoded(l), auth, now()); e != nil {
				return e
			}
		}
		if _, e = tx.Exec("DELETE FROM sessions WHERE digest=?", old); e != nil {
			return e
		}
		_, e = tx.Exec("INSERT INTO sessions VALUES (?,?,?)", hash(sid), id.Subject, now()+43200)
		return e
	})
	if e != nil {
		bad(w, e)
		return
	}
	s.setCookie(w, "session", sid, 43200)
	http.Redirect(w, r, next, http.StatusSeeOther)
}

// Revalidate both web and connector identities against the same provider. A
// transient outage suspends access; an explicit withdrawal invalidates all grants.
func (s *Server) membership(ctx context.Context, owner string) error {
	n := sha256.Sum256([]byte(owner))
	lock := &s.recheck[n[0]%32]
	lock.Lock()
	defer lock.Unlock()
	var check int64
	var data []byte
	if e := s.db.QueryRowContext(ctx, "SELECT authorization,checked FROM owners WHERE owner=?", owner).Scan(&data, &check); e != nil || len(data) == 0 {
		return errUnauthorized
	}
	if check+300 > now() {
		return nil
	}
	refresh, e := s.sealed.Open(nil, nil, data, []byte(owner))
	if e != nil {
		return errTemporary
	}
	if s.discover(ctx) != nil {
		return errTemporary
	}
	ctx = oidc.ClientContext(ctx, s.client)
	tok, e := s.login.TokenSource(ctx, &oauth2.Token{RefreshToken: string(refresh)}).Token()
	if e != nil {
		var ret *oauth2.RetrieveError
		if !errors.As(e, &ret) || ret.ErrorCode != "invalid_grant" && ret.ErrorCode != "refresh_token_not_found" && ret.ErrorCode != "refresh_token_already_used" {
			return errTemporary
		}
		return s.withdraw(ctx, owner, data)
	}
	if tok.RefreshToken == "" {
		return errTemporary
	}
	// Persist rotation before continuing to userinfo in case the provider is busy.
	rotated := s.sealed.Seal(nil, nil, []byte(tok.RefreshToken), []byte(owner))
	res, e := s.db.ExecContext(context.WithoutCancel(ctx), "UPDATE owners SET authorization=? WHERE owner=? AND authorization=?", rotated, owner, data)
	if e != nil {
		return errTemporary
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return errTemporary
	}
	if e = s.verifiedAccess(ctx, owner, tok); errors.Is(e, errForbidden) {
		return s.withdraw(ctx, owner, rotated)
	} else if e != nil {
		return e
	}
	_, e = s.db.ExecContext(ctx, "UPDATE owners SET checked=? WHERE owner=? AND authorization=?", now(), owner, rotated)
	return e
}
func (s *Server) withdraw(ctx context.Context, owner string, prev []byte) error {
	err := s.transaction(context.WithoutCancel(ctx), func(tx *sql.Tx) error {
		r, e := tx.Exec("UPDATE owners SET authorization=X'',checked=0 WHERE owner=? AND authorization=?", owner, prev)
		if e != nil {
			return e
		}
		if n, _ := r.RowsAffected(); n != 1 {
			return nil
		}
		for _, t := range []string{"sessions", "consent", "connections", "imports"} {
			if _, e := tx.Exec("DELETE FROM "+t+" WHERE owner=?", owner); e != nil {
				return e
			}
		}
		return nil
	})
	if err != nil {
		return errTemporary
	}
	return errUnauthorized
}
func (s *Server) identity(r *http.Request) (user, error) {
	raw := s.readCookie(r, "session")
	if raw == "" {
		return user{}, errUnauthorized
	}
	u := user{session: hash(raw), csrf: hash("api/" + raw)}
	if e := s.db.QueryRowContext(r.Context(), "SELECT owner FROM sessions WHERE digest=? AND expires>?", u.session, now()).Scan(&u.owner); e != nil {
		return user{}, errUnauthorized
	}
	return u, s.membership(r.Context(), u.owner)
}
func (s *Server) session(w http.ResponseWriter, r *http.Request) {
	u, e := s.identity(r)
	if e != nil && !errors.Is(e, errUnauthorized) {
		bad(w, e)
		return
	}
	out := m{"signedIn": e == nil, "account": s.cfg.Account, "release": library.Release}
	if e == nil {
		var version int
		if e = s.db.QueryRowContext(r.Context(), "SELECT version FROM owners WHERE owner=?", u.owner).Scan(&version); e != nil {
			bad(w, e)
			return
		}
		out["version"] = version
		out["steamDirect"] = s.cfg.SteamKey != ""
		out["coverSearch"] = s.igdbEnabled()
		out["csrf"] = u.csrf
		out["handle"] = handle(u.owner)
	}
	respond(w, 200, out)
}
func handle(id string) string { return "p_" + hash("invite/" + id)[:16] }
func (s *Server) logout(w http.ResponseWriter, r *http.Request, u user) error {
	if _, e := s.db.ExecContext(r.Context(), "DELETE FROM sessions WHERE digest=? AND owner=?", u.session, u.owner); e != nil {
		return e
	}
	s.setCookie(w, "session", "", -1)
	w.WriteHeader(http.StatusNoContent)
	return nil
}
