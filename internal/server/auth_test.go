package server_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/arthursyberg/ollinone-help-wiki/internal/server"
	"github.com/arthursyberg/ollinone-help-wiki/internal/wiki"
)

func testLibrary(t *testing.T) *wiki.Library {
	t.Helper()
	fsys := fstest.MapFS{
		"signing-in.md": &fstest.MapFile{Data: []byte(`---
title: Signing in
group: For everyone
order: 1
release: 2026.12.0
---

# Signing in

Use your password. See [Your security](your-security.md) or [OllinOne](https://github.com/arthursyberg/OllinOne).
`)},
		"your-security.md": &fstest.MapFile{Data: []byte(`---
title: Your security
group: For everyone
order: 2
release: 2026.12.0
---

# Your security

Turn on two-factor sign-in.
`)},
	}
	lib, err := wiki.LoadPages(fsys)
	if err != nil {
		t.Fatalf("LoadPages: %v", err)
	}
	return lib
}

func TestHealthzIndependentOfHub(t *testing.T) {
	h := server.New(testLibrary(t), server.Config{
		OIDCDiscoveryURL: "http://127.0.0.1:1/.well-known/openid-configuration",
		OIDCClientID:     "fyi.ollinone.helpwiki",
		SessionKey:       "test-secret-session-key",
	})

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /healthz status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestUnauthenticatedRedirectsToLogin(t *testing.T) {
	h := server.New(testLibrary(t), server.Config{
		OIDCDiscoveryURL: "http://127.0.0.1:1/.well-known/openid-configuration",
		OIDCClientID:     "fyi.ollinone.helpwiki",
		SessionKey:       "test-secret-session-key",
	})

	for _, tc := range []struct {
		path         string
		wantLocation string
	}{
		{"/", "/login"},
		{"/signing-in", "/login?return_to=%2Fsigning-in"},
		{"/unknown-slug", "/login?return_to=%2Funknown-slug"},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusFound {
			t.Errorf("GET %s status = %d, want %d", tc.path, rec.Code, http.StatusFound)
		}
		if loc := rec.Header().Get("Location"); loc != tc.wantLocation {
			t.Errorf("GET %s Location = %q, want %q", tc.path, loc, tc.wantLocation)
		}
		body := rec.Body.String()
		if strings.Contains(body, "Signing in") || strings.Contains(body, "Use your password") {
			t.Errorf("GET %s leaked content in unauthenticated response", tc.path)
		}
	}
}

func findCookie(cookies []*http.Cookie, name string) *http.Cookie {
	for _, c := range cookies {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func signInViaOIDC(t *testing.T, h http.Handler, provider *mockOIDCProvider, returnTo string) *http.Cookie {
	t.Helper()
	loginPath := "/login"
	if returnTo != "" {
		loginPath += "?return_to=" + url.QueryEscape(returnTo)
	}
	req := httptest.NewRequest(http.MethodGet, loginPath, nil)
	req.Host = "help.example.com"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("GET %s status = %d, want %d (body=%s)", loginPath, rec.Code, http.StatusFound, rec.Body.String())
	}
	authCookie := findCookie(rec.Result().Cookies(), "__Host-helpwiki_auth")
	if authCookie == nil {
		t.Fatalf("missing __Host-helpwiki_auth cookie")
	}

	// Hit mock Hub /authorize without following redirect automatically.
	noFollow := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	authResp, err := noFollow.Get(rec.Header().Get("Location"))
	if err != nil {
		t.Fatalf("GET authorize: %v", err)
	}
	authResp.Body.Close()
	if authResp.StatusCode != http.StatusFound {
		t.Fatalf("authorize status = %d, want %d", authResp.StatusCode, http.StatusFound)
	}

	cbURL, err := url.Parse(authResp.Header.Get("Location"))
	if err != nil {
		t.Fatalf("parse callback URL: %v", err)
	}
	cbReq := httptest.NewRequest(http.MethodGet, cbURL.RequestURI(), nil)
	cbReq.Host = "help.example.com"
	cbReq.AddCookie(authCookie)
	cbRec := httptest.NewRecorder()
	h.ServeHTTP(cbRec, cbReq)

	if cbRec.Code != http.StatusFound {
		t.Fatalf("GET /auth/callback status = %d, want %d (body=%s)", cbRec.Code, http.StatusFound, cbRec.Body.String())
	}
	sessCookie := findCookie(cbRec.Result().Cookies(), "__Host-helpwiki_session")
	if sessCookie == nil || sessCookie.Value == "" {
		t.Fatalf("missing __Host-helpwiki_session cookie")
	}
	return sessCookie
}

func TestLoginAndCallbackFlow(t *testing.T) {
	provider := newMockOIDCProvider(t, "fyi.ollinone.helpwiki", "user-123")
	h := server.New(testLibrary(t), server.Config{
		OIDCDiscoveryURL: provider.Server.URL + "/.well-known/openid-configuration",
		OIDCClientID:     "fyi.ollinone.helpwiki",
		SessionKey:       "test-secret-session-key",
		HTTPClient:       provider.Server.Client(),
	})

	req := httptest.NewRequest(http.MethodGet, "/login?return_to=/signing-in", nil)
	req.Host = "help.example.com"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("GET /login status = %d, want %d", rec.Code, http.StatusFound)
	}

	authCookie := findCookie(rec.Result().Cookies(), "__Host-helpwiki_auth")
	if authCookie == nil {
		t.Fatal("missing __Host-helpwiki_auth cookie")
	}
	if !authCookie.HttpOnly || !authCookie.Secure || authCookie.Path != "/" || authCookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("auth cookie attributes = %+v, want HttpOnly, Secure, Path=/, SameSite=Lax", authCookie)
	}
	if authCookie.MaxAge != 600 {
		t.Errorf("auth cookie MaxAge = %d, want 600", authCookie.MaxAge)
	}

	authLoc, err := url.Parse(rec.Header().Get("Location"))
	if err != nil {
		t.Fatalf("parse Location: %v", err)
	}
	q := authLoc.Query()
	if q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" {
		t.Errorf("missing S256 PKCE params in authorize URL: %v", q)
	}
	if q.Get("state") == "" || q.Get("nonce") == "" {
		t.Errorf("missing state/nonce in authorize URL: %v", q)
	}
	for _, scope := range []string{"openid", "profile", "offline_access"} {
		if !strings.Contains(q.Get("scope"), scope) {
			t.Errorf("scope %q missing %q", q.Get("scope"), scope)
		}
	}

	// Complete callback
	noFollow := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	authResp, err := noFollow.Get(rec.Header().Get("Location"))
	if err != nil {
		t.Fatalf("GET authorize: %v", err)
	}
	authResp.Body.Close()

	cbURL, _ := url.Parse(authResp.Header.Get("Location"))
	cbReq := httptest.NewRequest(http.MethodGet, cbURL.RequestURI(), nil)
	cbReq.Host = "help.example.com"
	cbReq.AddCookie(authCookie)
	cbRec := httptest.NewRecorder()
	h.ServeHTTP(cbRec, cbReq)

	if cbRec.Code != http.StatusFound {
		t.Fatalf("callback status = %d, want %d (body=%s)", cbRec.Code, http.StatusFound, cbRec.Body.String())
	}
	if got := cbRec.Header().Get("Location"); got != "/signing-in" {
		t.Errorf("callback Location = %q, want /signing-in", got)
	}

	clearedAuth := findCookie(cbRec.Result().Cookies(), "__Host-helpwiki_auth")
	if clearedAuth == nil || clearedAuth.MaxAge >= 0 {
		t.Errorf("expected __Host-helpwiki_auth to be cleared on callback, got %+v", clearedAuth)
	}

	sessCookie := findCookie(cbRec.Result().Cookies(), "__Host-helpwiki_session")
	if sessCookie == nil || sessCookie.Value == "" {
		t.Fatal("missing __Host-helpwiki_session cookie")
	}
	if !sessCookie.HttpOnly || !sessCookie.Secure || sessCookie.Path != "/" || sessCookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("session cookie attributes = %+v, want HttpOnly, Secure, Path=/, SameSite=Lax", sessCookie)
	}

	// Now authenticated GET /signing-in succeeds
	pageReq := httptest.NewRequest(http.MethodGet, "/signing-in", nil)
	pageReq.AddCookie(sessCookie)
	pageRec := httptest.NewRecorder()
	h.ServeHTTP(pageRec, pageReq)
	if pageRec.Code != http.StatusOK {
		t.Fatalf("authenticated GET /signing-in status = %d, want %d", pageRec.Code, http.StatusOK)
	}
	if !strings.Contains(pageRec.Body.String(), "Use your password.") {
		t.Errorf("authenticated GET /signing-in missing page content")
	}
}

func TestLoginNonLocalReturnToFallsBackToRoot(t *testing.T) {
	provider := newMockOIDCProvider(t, "fyi.ollinone.helpwiki", "user-123")
	h := server.New(testLibrary(t), server.Config{
		OIDCDiscoveryURL: provider.Server.URL,
		OIDCClientID:     "fyi.ollinone.helpwiki",
		SessionKey:       "test-secret-session-key",
		HTTPClient:       provider.Server.Client(),
	})

	for _, bad := range []string{
		"https://evil.example.com/phish",
		"//evil.example.com/phish",
		`/\evil.example.com`,
		"javascript:alert(1)",
	} {
		req := httptest.NewRequest(http.MethodGet, "/login?return_to="+url.QueryEscape(bad), nil)
		req.Host = "help.example.com"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		authCookie := findCookie(rec.Result().Cookies(), "__Host-helpwiki_auth")
		if authCookie == nil {
			t.Fatalf("missing auth cookie for %q", bad)
		}

		noFollow := &http.Client{
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		}
		authResp, err := noFollow.Get(rec.Header().Get("Location"))
		if err != nil {
			t.Fatalf("GET authorize: %v", err)
		}
		authResp.Body.Close()

		cbURL, _ := url.Parse(authResp.Header.Get("Location"))
		cbReq := httptest.NewRequest(http.MethodGet, cbURL.RequestURI(), nil)
		cbReq.Host = "help.example.com"
		cbReq.AddCookie(authCookie)
		cbRec := httptest.NewRecorder()
		h.ServeHTTP(cbRec, cbReq)

		if cbRec.Code != http.StatusFound {
			t.Fatalf("callback for %q status = %d, want 302", bad, cbRec.Code)
		}
		if got := cbRec.Header().Get("Location"); got != "/" {
			t.Errorf("return_to %q redirected to %q, want /", bad, got)
		}
	}
}

func TestCallbackRejectsInvalidStateAndNonce(t *testing.T) {
	provider := newMockOIDCProvider(t, "fyi.ollinone.helpwiki", "user-123")
	h := server.New(testLibrary(t), server.Config{
		OIDCDiscoveryURL: provider.Server.URL,
		OIDCClientID:     "fyi.ollinone.helpwiki",
		SessionKey:       "test-secret-session-key",
		HTTPClient:       provider.Server.Client(),
	})

	// 1. State mismatch
	req := httptest.NewRequest(http.MethodGet, "/login", nil)
	req.Host = "help.example.com"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	authCookie := findCookie(rec.Result().Cookies(), "__Host-helpwiki_auth")

	cbReq := httptest.NewRequest(http.MethodGet, "/auth/callback?code=abc&state=wrong-state", nil)
	cbReq.Host = "help.example.com"
	cbReq.AddCookie(authCookie)
	cbRec := httptest.NewRecorder()
	h.ServeHTTP(cbRec, cbReq)
	if cbRec.Code < 400 {
		t.Errorf("state mismatch status = %d, want 4xx", cbRec.Code)
	}
	if findCookie(cbRec.Result().Cookies(), "__Host-helpwiki_session") != nil {
		t.Error("state mismatch must not set session cookie")
	}

	// 2. Nonce mismatch in ID token
	provider.mu.Lock()
	provider.tamperNonce = "wrong-nonce"
	provider.mu.Unlock()

	req2 := httptest.NewRequest(http.MethodGet, "/login", nil)
	req2.Host = "help.example.com"
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	authCookie2 := findCookie(rec2.Result().Cookies(), "__Host-helpwiki_auth")

	noFollow := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	authResp, err := noFollow.Get(rec2.Header().Get("Location"))
	if err != nil {
		t.Fatalf("GET authorize: %v", err)
	}
	authResp.Body.Close()

	cbURL, _ := url.Parse(authResp.Header.Get("Location"))
	cbReq2 := httptest.NewRequest(http.MethodGet, cbURL.RequestURI(), nil)
	cbReq2.Host = "help.example.com"
	cbReq2.AddCookie(authCookie2)
	cbRec2 := httptest.NewRecorder()
	h.ServeHTTP(cbRec2, cbReq2)
	if cbRec2.Code < 400 {
		t.Errorf("nonce mismatch status = %d, want 4xx", cbRec2.Code)
	}
	if findCookie(cbRec2.Result().Cookies(), "__Host-helpwiki_session") != nil {
		t.Error("nonce mismatch must not set session cookie")
	}
}

func TestTransparentRefreshAfter15Minutes(t *testing.T) {
	provider := newMockOIDCProvider(t, "fyi.ollinone.helpwiki", "user-123")
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	h := server.New(testLibrary(t), server.Config{
		OIDCDiscoveryURL: provider.Server.URL,
		OIDCClientID:     "fyi.ollinone.helpwiki",
		SessionKey:       "test-secret-session-key",
		HTTPClient:       provider.Server.Client(),
		Now:              func() time.Time { return now },
	})

	sessCookie := signInViaOIDC(t, h, provider, "/")

	// Within 15m window: no refresh call.
	now = now.Add(14 * time.Minute)
	req1 := httptest.NewRequest(http.MethodGet, "/signing-in", nil)
	req1.Host = "help.example.com"
	req1.AddCookie(sessCookie)
	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("GET /signing-in within window status = %d, want 200", rec1.Code)
	}
	if provider.refreshCount != 0 {
		t.Fatalf("refreshCount within window = %d, want 0", provider.refreshCount)
	}

	// Past 15m window: transparent refresh + new session cookie.
	now = now.Add(2 * time.Minute)
	req2 := httptest.NewRequest(http.MethodGet, "/signing-in", nil)
	req2.Host = "help.example.com"
	req2.AddCookie(sessCookie)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("GET /signing-in after 15m status = %d, want 200", rec2.Code)
	}
	if !strings.Contains(rec2.Body.String(), "Use your password.") {
		t.Error("expected page content after transparent refresh")
	}
	if provider.refreshCount != 1 {
		t.Fatalf("refreshCount = %d, want 1", provider.refreshCount)
	}
	newSessCookie := findCookie(rec2.Result().Cookies(), "__Host-helpwiki_session")
	if newSessCookie == nil || newSessCookie.Value == "" || newSessCookie.Value == sessCookie.Value {
		t.Fatalf("expected rotated __Host-helpwiki_session cookie after refresh")
	}

	// Next 16m later with rotated cookie also refreshes transparently.
	now = now.Add(16 * time.Minute)
	req3 := httptest.NewRequest(http.MethodGet, "/", nil)
	req3.Host = "help.example.com"
	req3.AddCookie(newSessCookie)
	rec3 := httptest.NewRecorder()
	h.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusOK {
		t.Fatalf("GET / after second 15m status = %d, want 200", rec3.Code)
	}
	if provider.refreshCount != 2 {
		t.Fatalf("refreshCount = %d, want 2", provider.refreshCount)
	}
}

func TestConcurrentTabRefreshLosingTabRedirectsToLogin(t *testing.T) {
	provider := newMockOIDCProvider(t, "fyi.ollinone.helpwiki", "user-123")
	now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	h := server.New(testLibrary(t), server.Config{
		OIDCDiscoveryURL: provider.Server.URL,
		OIDCClientID:     "fyi.ollinone.helpwiki",
		SessionKey:       "test-secret-session-key",
		HTTPClient:       provider.Server.Client(),
		Now:              func() time.Time { return now },
	})

	sessCookie := signInViaOIDC(t, h, provider, "/")
	now = now.Add(16 * time.Minute)

	// Winning tab consumes the single-use refresh token.
	tab1 := httptest.NewRequest(http.MethodGet, "/signing-in", nil)
	tab1.Host = "help.example.com"
	tab1.AddCookie(sessCookie)
	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, tab1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("tab1 status = %d, want 200", rec1.Code)
	}

	// Losing tab still has the old refresh token; falls back to /login.
	tab2 := httptest.NewRequest(http.MethodGet, "/your-security", nil)
	tab2.Host = "help.example.com"
	tab2.AddCookie(sessCookie)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, tab2)
	if rec2.Code != http.StatusFound {
		t.Fatalf("tab2 status = %d, want 302", rec2.Code)
	}
	if got := rec2.Header().Get("Location"); got != "/login?return_to=%2Fyour-security" {
		t.Errorf("tab2 Location = %q, want /login?return_to=%%2Fyour-security", got)
	}
	cleared := findCookie(rec2.Result().Cookies(), "__Host-helpwiki_session")
	if cleared == nil || cleared.MaxAge >= 0 {
		t.Errorf("expected losing tab to clear session cookie, got %+v", cleared)
	}
}

func TestLogoutRevokesRefreshTokenAndClearsCookie(t *testing.T) {
	provider := newMockOIDCProvider(t, "fyi.ollinone.helpwiki", "user-123")
	h := server.New(testLibrary(t), server.Config{
		OIDCDiscoveryURL: provider.Server.URL,
		OIDCClientID:     "fyi.ollinone.helpwiki",
		SessionKey:       "test-secret-session-key",
		HTTPClient:       provider.Server.Client(),
	})

	sessCookie := signInViaOIDC(t, h, provider, "/")

	req := httptest.NewRequest(http.MethodPost, "/logout", nil)
	req.Host = "help.example.com"
	req.AddCookie(sessCookie)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("POST /logout status = %d, want 200", rec.Code)
	}
	cleared := findCookie(rec.Result().Cookies(), "__Host-helpwiki_session")
	if cleared == nil || cleared.MaxAge >= 0 {
		t.Errorf("expected __Host-helpwiki_session to be cleared, got %+v", cleared)
	}

	provider.mu.Lock()
	revokedCount := len(provider.revokedTokens)
	provider.mu.Unlock()
	if revokedCount != 1 {
		t.Errorf("revokedTokens count = %d, want 1", revokedCount)
	}
}

func TestLogoutClearsCookieEvenWhenHubUnreachable(t *testing.T) {
	provider := newMockOIDCProvider(t, "fyi.ollinone.helpwiki", "user-123")
	h := server.New(testLibrary(t), server.Config{
		OIDCDiscoveryURL: provider.Server.URL,
		OIDCClientID:     "fyi.ollinone.helpwiki",
		SessionKey:       "test-secret-session-key",
		HTTPClient:       provider.Server.Client(),
	})

	sessCookie := signInViaOIDC(t, h, provider, "/")
	provider.Server.Close()

	req := httptest.NewRequest(http.MethodPost, "/logout", nil)
	req.Host = "help.example.com"
	req.AddCookie(sessCookie)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("POST /logout status = %d, want 200", rec.Code)
	}
	cleared := findCookie(rec.Result().Cookies(), "__Host-helpwiki_session")
	if cleared == nil || cleared.MaxAge >= 0 {
		t.Errorf("expected __Host-helpwiki_session to be cleared even when Hub unreachable, got %+v", cleared)
	}
}
