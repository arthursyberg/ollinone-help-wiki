package server_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/arthursyberg/ollinone-help-wiki/internal/server"
	"github.com/arthursyberg/ollinone-help-wiki/internal/wiki"
)

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	fsys := fstest.MapFS{
		"signing-in.md": &fstest.MapFile{Data: []byte(`---
title: Signing in
group: For everyone
order: 1
release: 2026.12.0
---

Use your password. See [Your security](your-security.md) or [OllinOne](https://github.com/arthursyberg/OllinOne).
`)},
		"your-security.md": &fstest.MapFile{Data: []byte(`---
title: Your security
group: For everyone
order: 2
release: 2026.12.0
---

Turn on two-factor sign-in.
`)},
	}
	lib, err := wiki.LoadPages(fsys)
	if err != nil {
		t.Fatalf("LoadPages: %v", err)
	}
	return server.New(lib)
}

func TestHealthz(t *testing.T) {
	h := newTestHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("GET /healthz status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestContentsPage(t *testing.T) {
	h := newTestHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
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
	h := newTestHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/signing-in", nil)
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
	h := newTestHandler(t)
	for _, path := range []string{"/does-not-exist", "/nested/path"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want %d", path, rec.Code, http.StatusNotFound)
		}
	}
}
