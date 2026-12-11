package server_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/arthursyberg/ollinone-help-wiki/internal/server"
)

func newAuthenticatedTestServer(t *testing.T) (http.Handler, *http.Cookie) {
	t.Helper()
	provider := newMockOIDCProvider(t, "fyi.ollinone.helpwiki", "user-123")
	h := server.New(testLibrary(t), server.Config{
		OIDCDiscoveryURL: provider.Server.URL,
		OIDCClientID:     "fyi.ollinone.helpwiki",
		SessionKey:       "test-session-key",
		HTTPClient:       provider.Server.Client(),
	})
	sessCookie := signInViaOIDC(t, h, provider, "/")
	return h, sessCookie
}

func TestHealthz(t *testing.T) {
	h := server.New(testLibrary(t), server.Config{SessionKey: "test-session-key"})
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("GET /healthz status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestContentsPage(t *testing.T) {
	h, sessCookie := newAuthenticatedTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(sessCookie)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	for _, want := range []string{"For everyone", "Signing in", `href="/signing-in"`, "prefers-color-scheme"} {
		if !strings.Contains(body, want) {
			t.Errorf("GET / body missing %q", want)
		}
	}
	if strings.Contains(strings.ToLower(body), "<script") {
		t.Error("GET / must not include any <script> tags")
	}
	if strings.Contains(body, `<link `) {
		t.Error("GET / must not include external <link> asset requests")
	}
}

func TestHelpPage(t *testing.T) {
	h, sessCookie := newAuthenticatedTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/signing-in", nil)
	req.AddCookie(sessCookie)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /signing-in status = %d, want %d", rec.Code, http.StatusOK)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"Signing in",
		"Use your password.",
		`href="/your-security"`,
		`href="https://github.com/arthursyberg/OllinOne"`,
		`href="/"`,
		"2026.12.0",
		"prefers-color-scheme",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("GET /signing-in body missing %q", want)
		}
	}
	if strings.Contains(strings.ToLower(body), "<script") {
		t.Error("GET /signing-in must not include any <script> tags")
	}
}

func TestUnknownSlugReturns404(t *testing.T) {
	h, sessCookie := newAuthenticatedTestServer(t)
	for _, path := range []string{"/does-not-exist", "/nested/path"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.AddCookie(sessCookie)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want %d", path, rec.Code, http.StatusNotFound)
		}
	}
}
