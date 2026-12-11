package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/arthursyberg/ollinone-help-wiki/internal/server"
)

func newPhoneTestServer(t *testing.T, provider *mockOIDCProvider) http.Handler {
	t.Helper()
	return server.New(testLibrary(t), server.Config{
		OIDCDiscoveryURL: provider.Server.URL,
		OIDCClientID:     "fyi.ollinone.helpwiki",
		OIDCClientSecret: "test-client-secret",
		SessionKey:       "test-session-key",
		HTTPClient:       provider.Server.Client(),
	})
}

func TestPhonePages_RejectsMissingOrMalformedBearerToken(t *testing.T) {
	provider := newMockOIDCProvider(t, "fyi.ollinone.helpwiki", "user-123")
	h := newPhoneTestServer(t, provider)

	cases := []struct {
		name   string
		header string
	}{
		{name: "missing header", header: ""},
		{name: "basic auth", header: "Basic dXNlcjpwYXNz"},
		{name: "bearer without token", header: "Bearer"},
		{name: "bearer blank token", header: "Bearer   "},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/phone/pages", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Errorf("GET /phone/pages (%s) status = %d, want %d", tc.name, rec.Code, http.StatusUnauthorized)
			}
		})
	}

	provider.mu.Lock()
	calls := provider.introspectCalls
	provider.mu.Unlock()
	if calls != 0 {
		t.Errorf("expected 0 introspection calls for missing/malformed headers, got %d", calls)
	}
}

func TestPhonePages_RejectsWebAppTokenAndInactiveTokens(t *testing.T) {
	provider := newMockOIDCProvider(t, "fyi.ollinone.helpwiki", "user-123")
	provider.mu.Lock()
	provider.introspectionTokens["web-app-token"] = mockIntrospectionToken{
		Active:   true,
		ClientID: "fyi.ollinone.helpwiki",
	}
	provider.introspectionTokens["inactive-phone-token"] = mockIntrospectionToken{
		Active:   false,
		ClientID: "phone:fyi.ollinone.helpwiki",
	}
	provider.introspectionTokens["other-phone-token"] = mockIntrospectionToken{
		Active:   true,
		ClientID: "phone:com.example.other",
	}
	provider.mu.Unlock()

	h := newPhoneTestServer(t, provider)

	for _, token := range []string{"web-app-token", "inactive-phone-token", "other-phone-token", "unknown-token"} {
		req := httptest.NewRequest(http.MethodGet, "/phone/pages", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("GET /phone/pages with %q status = %d, want %d", token, rec.Code, http.StatusUnauthorized)
		}
	}
}

func TestPhonePages_FailsClosedOnIntrospectionAndDiscoveryErrors(t *testing.T) {
	t.Run("missing discovery url", func(t *testing.T) {
		h := server.New(testLibrary(t), server.Config{SessionKey: "test-session-key"})
		req := httptest.NewRequest(http.MethodGet, "/phone/pages", nil)
		req.Header.Set("Authorization", "Bearer some-token")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("discovery HTTP error", func(t *testing.T) {
		provider := newMockOIDCProvider(t, "fyi.ollinone.helpwiki", "user-123")
		provider.mu.Lock()
		provider.failDiscovery = true
		provider.mu.Unlock()
		h := newPhoneTestServer(t, provider)

		req := httptest.NewRequest(http.MethodGet, "/phone/pages", nil)
		req.Header.Set("Authorization", "Bearer some-token")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("missing introspection_endpoint in discovery", func(t *testing.T) {
		provider := newMockOIDCProvider(t, "fyi.ollinone.helpwiki", "user-123")
		provider.mu.Lock()
		provider.omitIntrospectionEndpoint = true
		provider.mu.Unlock()
		h := newPhoneTestServer(t, provider)

		req := httptest.NewRequest(http.MethodGet, "/phone/pages", nil)
		req.Header.Set("Authorization", "Bearer some-token")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("introspection HTTP 500", func(t *testing.T) {
		provider := newMockOIDCProvider(t, "fyi.ollinone.helpwiki", "user-123")
		provider.mu.Lock()
		provider.introspectStatus = http.StatusInternalServerError
		provider.mu.Unlock()
		h := newPhoneTestServer(t, provider)

		req := httptest.NewRequest(http.MethodGet, "/phone/pages", nil)
		req.Header.Set("Authorization", "Bearer some-token")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("introspection invalid JSON", func(t *testing.T) {
		provider := newMockOIDCProvider(t, "fyi.ollinone.helpwiki", "user-123")
		provider.mu.Lock()
		provider.introspectRawBody = "{not-json"
		provider.mu.Unlock()
		h := newPhoneTestServer(t, provider)

		req := httptest.NewRequest(http.MethodGet, "/phone/pages", nil)
		req.Header.Set("Authorization", "Bearer some-token")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})
}

func TestPhonePages_ValidSisterAppTokenReturnsPagesJSONAndIntrospectsEveryCall(t *testing.T) {
	provider := newMockOIDCProvider(t, "fyi.ollinone.helpwiki", "user-123")
	provider.mu.Lock()
	provider.introspectionTokens["sister-token"] = mockIntrospectionToken{
		Active:   true,
		ClientID: "phone:fyi.ollinone.helpwiki",
	}
	provider.mu.Unlock()

	h := newPhoneTestServer(t, provider)

	req := httptest.NewRequest(http.MethodGet, "/phone/pages", nil)
	req.Header.Set("Authorization", "Bearer sister-token")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /phone/pages status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	etag := rec.Header().Get("ETag")
	if etag == "" || !strings.HasPrefix(etag, `"`) || !strings.HasSuffix(etag, `"`) {
		t.Errorf("ETag = %q, want quoted ETag", etag)
	}

	var payload struct {
		Pages []struct {
			Slug     string `json:"slug"`
			Title    string `json:"title"`
			Group    string `json:"group"`
			Order    int    `json:"order"`
			Release  string `json:"release"`
			Markdown string `json:"markdown"`
		} `json:"pages"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("json.Unmarshal: %v (body=%s)", err, rec.Body.String())
	}
	if len(payload.Pages) != 2 {
		t.Fatalf("len(pages) = %d, want 2", len(payload.Pages))
	}
	first := payload.Pages[0]
	if first.Slug != "signing-in" || first.Title != "Signing in" || first.Group != "For everyone" || first.Order != 1 || first.Release != "2026.12.0" {
		t.Errorf("unexpected first page metadata: %+v", first)
	}
	if !strings.Contains(first.Markdown, "Use your password.") || !strings.Contains(first.Markdown, "your-security.md") {
		t.Errorf("expected raw markdown in first page, got %q", first.Markdown)
	}

	provider.mu.Lock()
	calls := provider.introspectCalls
	basicOK := provider.lastIntrospectBasicOK
	basicUser := provider.lastIntrospectBasicUser
	basicPass := provider.lastIntrospectBasicPass
	// Revoke token for next call to verify introspection runs on every call.
	delete(provider.introspectionTokens, "sister-token")
	provider.mu.Unlock()

	if calls != 1 {
		t.Errorf("introspectCalls = %d, want 1", calls)
	}
	if !basicOK || basicUser != "fyi.ollinone.helpwiki" || basicPass != "test-client-secret" {
		t.Errorf("introspection BasicAuth = (%v, %q, %q), want (true, %q, %q)", basicOK, basicUser, basicPass, "fyi.ollinone.helpwiki", "test-client-secret")
	}

	// Second call with revoked token must fail closed with 401.
	req2 := httptest.NewRequest(http.MethodGet, "/phone/pages", nil)
	req2.Header.Set("Authorization", "Bearer sister-token")
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusUnauthorized {
		t.Errorf("second GET /phone/pages after revocation status = %d, want %d", rec2.Code, http.StatusUnauthorized)
	}
}

func TestPhonePages_ETagAndNotModified(t *testing.T) {
	provider := newMockOIDCProvider(t, "fyi.ollinone.helpwiki", "user-123")
	provider.mu.Lock()
	provider.introspectionTokens["sister-token"] = mockIntrospectionToken{
		Active:   true,
		ClientID: "phone:fyi.ollinone.helpwiki",
	}
	provider.mu.Unlock()

	h := newPhoneTestServer(t, provider)

	// Initial fetch to get ETag.
	req1 := httptest.NewRequest(http.MethodGet, "/phone/pages", nil)
	req1.Header.Set("Authorization", "Bearer sister-token")
	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("initial status = %d, want %d", rec1.Code, http.StatusOK)
	}
	etag := rec1.Header().Get("ETag")
	if etag == "" {
		t.Fatal("missing ETag header")
	}

	// Matching If-None-Match -> 304 Not Modified with empty body.
	for _, headerVal := range []string{etag, `"other", ` + etag, "*"} {
		req := httptest.NewRequest(http.MethodGet, "/phone/pages", nil)
		req.Header.Set("Authorization", "Bearer sister-token")
		req.Header.Set("If-None-Match", headerVal)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotModified {
			t.Errorf("If-None-Match=%q status = %d, want %d", headerVal, rec.Code, http.StatusNotModified)
		}
		if rec.Body.Len() != 0 {
			t.Errorf("If-None-Match=%q body len = %d, want 0", headerVal, rec.Body.Len())
		}
		if got := rec.Header().Get("ETag"); got != etag {
			t.Errorf("If-None-Match=%q ETag = %q, want %q", headerVal, got, etag)
		}
	}

	// Stale If-None-Match -> 200 OK with full body.
	reqStale := httptest.NewRequest(http.MethodGet, "/phone/pages", nil)
	reqStale.Header.Set("Authorization", "Bearer sister-token")
	reqStale.Header.Set("If-None-Match", `"stale-etag"`)
	recStale := httptest.NewRecorder()
	h.ServeHTTP(recStale, reqStale)
	if recStale.Code != http.StatusOK {
		t.Errorf("stale If-None-Match status = %d, want %d", recStale.Code, http.StatusOK)
	}
	if recStale.Body.Len() == 0 {
		t.Error("stale If-None-Match returned empty body")
	}

	// Matching If-None-Match without valid auth must still return 401.
	reqNoAuth := httptest.NewRequest(http.MethodGet, "/phone/pages", nil)
	reqNoAuth.Header.Set("If-None-Match", etag)
	recNoAuth := httptest.NewRecorder()
	h.ServeHTTP(recNoAuth, reqNoAuth)
	if recNoAuth.Code != http.StatusUnauthorized {
		t.Errorf("unauthenticated If-None-Match status = %d, want %d", recNoAuth.Code, http.StatusUnauthorized)
	}
}
