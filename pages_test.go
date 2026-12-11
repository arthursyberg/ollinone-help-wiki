package main

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/arthursyberg/ollinone-help-wiki/internal/wiki"
)

var expectedPages = []struct {
	slug  string
	title string
	group string
	order int
}{
	// Group 1: For everyone (4 pages)
	{"signing-in", "Signing in", "For everyone", 1},
	{"your-apps", "Your Apps", "For everyone", 2},
	{"your-security", "Your security", "For everyone", 3},
	{"connecting-a-phone", "Connecting a phone", "For everyone", 4},

	// Group 2: For Admins (8 pages)
	{"the-shop", "The Shop", "For Admins", 5},
	{"looking-after-apps", "Looking after Apps", "For Admins", 6},
	{"users", "Users", "For Admins", 7},
	{"restrictions", "Restrictions", "For Admins", 8},
	{"backups", "Backups", "For Admins", 9},
	{"the-recovery-kit", "The Recovery Kit", "For Admins", 10},
	{"the-tunnel", "The Tunnel", "For Admins", 11},
	{"when-something-breaks", "When something breaks", "For Admins", 12},

	// Group 3: For App Authors (3 pages)
	{"make-your-first-app", "Make your first App", "For App Authors", 13},
	{"test-your-app", "Test your App", "For App Authors", 14},
	{"publish-and-update-your-app", "Publish and update your App", "For App Authors", 15},
}

func TestAll15HelpPagesExistAndAppearOnContents(t *testing.T) {
	sub, err := fs.Sub(embeddedPages, "pages")
	if err != nil {
		t.Fatalf("fs.Sub: %v", err)
	}
	lib, err := wiki.LoadPages(sub)
	if err != nil {
		t.Fatalf("LoadPages: %v", err)
	}

	// Verify exact count of pages in pages/.
	entries, err := fs.ReadDir(sub, ".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	var mdCount int
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
			mdCount++
		}
	}
	if mdCount != len(expectedPages) {
		t.Errorf("found %d markdown files in pages/, want %d", mdCount, len(expectedPages))
	}

	// Verify all 15 pages appear in lib.Groups().
	inContents := make(map[string]bool)
	for _, g := range lib.Groups() {
		for _, p := range g.Pages {
			inContents[p.Slug] = true
		}
	}

	for _, want := range expectedPages {
		page, ok := lib.Get(want.slug)
		if !ok {
			t.Errorf("missing Help Page %q", want.slug)
			continue
		}
		if page.Title != want.title {
			t.Errorf("page %q Title = %q, want %q", want.slug, page.Title, want.title)
		}
		if page.Group != want.group {
			t.Errorf("page %q Group = %q, want %q", want.slug, page.Group, want.group)
		}
		if page.Order != want.order {
			t.Errorf("page %q Order = %d, want %d", want.slug, page.Order, want.order)
		}
		if page.Release == "" {
			t.Errorf("page %q has empty Release", want.slug)
		}
		if !inContents[want.slug] {
			t.Errorf("page %q missing from lib.Groups() contents", want.slug)
		}
		if !strings.Contains(string(page.HTML), "<h1>"+want.title+"</h1>") {
			t.Errorf("page %q rendered HTML missing <h1>%s</h1>", want.slug, want.title)
		}
	}
}

var mdLinkRe = regexp.MustCompile(`\[[^\]]+\]\(([^)]+)\)`)

func TestAllInternalLinksResolve(t *testing.T) {
	sub, err := fs.Sub(embeddedPages, "pages")
	if err != nil {
		t.Fatalf("fs.Sub: %v", err)
	}
	lib, err := wiki.LoadPages(sub)
	if err != nil {
		t.Fatalf("LoadPages: %v", err)
	}

	entries, err := fs.ReadDir(sub, ".")
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}

	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		data, err := fs.ReadFile(sub, e.Name())
		if err != nil {
			t.Fatalf("ReadFile %s: %v", e.Name(), err)
		}
		matches := mdLinkRe.FindAllStringSubmatch(string(data), -1)
		for _, m := range matches {
			target := m[1]
			if strings.Contains(target, "://") || strings.HasPrefix(target, "#") {
				continue
			}
			base, _, _ := strings.Cut(target, "#")
			base = strings.TrimPrefix(base, "./")
			if !strings.HasSuffix(base, ".md") || strings.Contains(base, "/") {
				t.Errorf("%s: internal link %q should be a relative <slug>.md link", e.Name(), target)
				continue
			}
			slug := strings.TrimSuffix(base, ".md")
			if _, ok := lib.Get(slug); !ok {
				t.Errorf("%s: internal link %q points to missing page %q", e.Name(), target, slug)
			}
		}
	}
}
