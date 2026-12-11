package server_test

import (
	"math"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestAccessibility_ContentsAndHelpPageSemantics(t *testing.T) {
	h, sessCookie := newAuthenticatedTestServer(t)

	for _, tc := range []struct {
		path        string
		needFooter  bool
		minNavLabel bool
	}{
		{"/", false, true},
		{"/signing-in", true, true},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		req.AddCookie(sessCookie)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", tc.path, rec.Code)
		}
		html := rec.Body.String()

		if !strings.Contains(html, `<html lang="en">`) {
			t.Errorf("%s: missing <html lang=\"en\">", tc.path)
		}
		if !strings.Contains(html, `<meta name="viewport" content="width=device-width, initial-scale=1">`) {
			t.Errorf("%s: missing accessible viewport meta tag", tc.path)
		}
		if strings.Contains(html, "user-scalable=no") || strings.Contains(html, "maximum-scale=1") {
			t.Errorf("%s: viewport meta disables zoom", tc.path)
		}
		if !strings.Contains(html, "<title>") {
			t.Errorf("%s: missing <title>", tc.path)
		}
		for _, tag := range []string{"<header>", "</header>", "<main>", "</main>"} {
			if !strings.Contains(html, tag) {
				t.Errorf("%s: missing landmark %s", tc.path, tag)
			}
		}
		if tc.needFooter && !strings.Contains(html, "<footer>") {
			t.Errorf("%s: missing <footer> landmark", tc.path)
		}
		if tc.minNavLabel && !strings.Contains(html, `<nav aria-label="`) {
			t.Errorf("%s: <nav> missing aria-label", tc.path)
		}

		checkHeadingHierarchy(t, tc.path, html)
		checkLinksHaveAccessibleText(t, tc.path, html)
	}
}

var (
	headingRe = regexp.MustCompile(`(?is)<h([1-6])[^>]*>(.*?)</h[1-6]>`)
	anchorRe  = regexp.MustCompile(`(?is)<a\b([^>]*)>(.*?)</a>`)
	hrefRe    = regexp.MustCompile(`(?i)\bhref="([^"]*)"`)
	tagRe     = regexp.MustCompile(`<[^>]+>`)
)

func checkHeadingHierarchy(t *testing.T, path, html string) {
	t.Helper()
	matches := headingRe.FindAllStringSubmatch(html, -1)
	if len(matches) == 0 {
		t.Fatalf("%s: no headings found", path)
	}
	h1Count := 0
	prevLevel := 0
	for _, m := range matches {
		level, _ := strconv.Atoi(m[1])
		text := strings.TrimSpace(tagRe.ReplaceAllString(m[2], ""))
		if text == "" {
			t.Errorf("%s: empty <h%d> heading", path, level)
		}
		if level == 1 {
			h1Count++
		}
		if prevLevel > 0 && level > prevLevel+1 {
			t.Errorf("%s: skipped heading level from h%d to h%d", path, prevLevel, level)
		}
		prevLevel = level
	}
	if h1Count != 1 {
		t.Errorf("%s: found %d <h1> elements, want exactly 1", path, h1Count)
	}
}

func checkLinksHaveAccessibleText(t *testing.T, path, html string) {
	t.Helper()
	matches := anchorRe.FindAllStringSubmatch(html, -1)
	if len(matches) == 0 {
		t.Fatalf("%s: no links found", path)
	}
	for _, m := range matches {
		attrs, inner := m[1], m[2]
		hm := hrefRe.FindStringSubmatch(attrs)
		if len(hm) < 2 || strings.TrimSpace(hm[1]) == "" {
			t.Errorf("%s: <a> missing non-empty href: %q", path, m[0])
		}
		text := strings.TrimSpace(tagRe.ReplaceAllString(inner, ""))
		if text == "" {
			t.Errorf("%s: <a> has empty link text: %q", path, m[0])
		}
	}
}

func TestAccessibility_LightAndDarkModeContrast(t *testing.T) {
	h, sessCookie := newAuthenticatedTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(sessCookie)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	html := rec.Body.String()

	if !strings.Contains(html, "color-scheme: light dark;") {
		t.Fatal("CSS missing color-scheme: light dark")
	}

	lightBlock, darkBlock := extractThemeBlocks(t, html)
	for _, theme := range []struct {
		name string
		vars map[string]string
	}{
		{"light", parseCSSVars(lightBlock)},
		{"dark", parseCSSVars(darkBlock)},
	} {
		pairs := [][2]string{
			{"--fg", "--bg"},
			{"--muted", "--bg"},
			{"--link", "--bg"},
			{"--fg", "--surface"},
		}
		for _, p := range pairs {
			fgHex, ok1 := theme.vars[p[0]]
			bgHex, ok2 := theme.vars[p[1]]
			if !ok1 || !ok2 {
				t.Fatalf("%s theme missing %s or %s", theme.name, p[0], p[1])
			}
			ratio := contrastRatio(t, fgHex, bgHex)
			if ratio < 4.5 {
				t.Errorf("%s theme %s (%s) on %s (%s) contrast = %.2f, want >= 4.5 (WCAG AA)",
					theme.name, p[0], fgHex, p[1], bgHex, ratio)
			}
		}
	}
}

func extractThemeBlocks(t *testing.T, html string) (string, string) {
	t.Helper()
	darkMarker := "@media (prefers-color-scheme: dark)"
	idx := strings.Index(html, darkMarker)
	if idx < 0 {
		t.Fatal("missing dark mode @media rule")
	}
	return html[:idx], html[idx:]
}

var cssVarRe = regexp.MustCompile(`(--[a-z-]+)\s*:\s*(#[0-9a-fA-F]{6})`)

func parseCSSVars(block string) map[string]string {
	vars := make(map[string]string)
	for _, m := range cssVarRe.FindAllStringSubmatch(block, -1) {
		vars[m[1]] = m[2]
	}
	return vars
}

func contrastRatio(t *testing.T, hex1, hex2 string) float64 {
	t.Helper()
	l1 := relativeLuminance(t, hex1)
	l2 := relativeLuminance(t, hex2)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func relativeLuminance(t *testing.T, hex string) float64 {
	t.Helper()
	hex = strings.TrimPrefix(hex, "#")
	if len(hex) != 6 {
		t.Fatalf("invalid hex color %q", hex)
	}
	r, _ := strconv.ParseUint(hex[0:2], 16, 8)
	g, _ := strconv.ParseUint(hex[2:4], 16, 8)
	b, _ := strconv.ParseUint(hex[4:6], 16, 8)

	linear := func(c uint64) float64 {
		s := float64(c) / 255.0
		if s <= 0.03928 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
}
