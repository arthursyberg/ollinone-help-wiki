package wiki_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/arthursyberg/ollinone-help-wiki/internal/wiki"
)

func TestParsePage_ValidFrontmatterAndMarkdown(t *testing.T) {
	src := []byte(`---
title: Signing in
group: For everyone
order: 1
release: 2026.12.0
---

# Signing in

Use your password and two-factor code.
`)

	page, err := wiki.ParsePage("signing-in", src)
	if err != nil {
		t.Fatalf("ParsePage returned unexpected error: %v", err)
	}
	if page.Slug != "signing-in" {
		t.Errorf("Slug = %q, want %q", page.Slug, "signing-in")
	}
	if page.Title != "Signing in" {
		t.Errorf("Title = %q, want %q", page.Title, "Signing in")
	}
	if page.Group != "For everyone" {
		t.Errorf("Group = %q, want %q", page.Group, "For everyone")
	}
	if page.Order != 1 {
		t.Errorf("Order = %d, want %d", page.Order, 1)
	}
	if page.Release != "2026.12.0" {
		t.Errorf("Release = %q, want %q", page.Release, "2026.12.0")
	}
	if !strings.Contains(string(page.HTML), "<p>Use your password and two-factor code.</p>") {
		t.Errorf("HTML = %q, want rendered paragraph", page.HTML)
	}
	wantMarkdown := "\n# Signing in\n\nUse your password and two-factor code.\n"
	if page.Markdown != wantMarkdown {
		t.Errorf("Markdown = %q, want %q", page.Markdown, wantMarkdown)
	}
}

func TestParsePage_RewritesRelativeMarkdownLinks(t *testing.T) {
	src := []byte(`---
title: Signing in
group: For everyone
order: 1
release: 2026.12.0
---

See [Your security](your-security.md), [Connecting a phone](./connecting-a-phone.md#qr), and [OllinOne](https://github.com/arthursyberg/OllinOne).
`)

	page, err := wiki.ParsePage("signing-in", src)
	if err != nil {
		t.Fatalf("ParsePage returned unexpected error: %v", err)
	}

	html := string(page.HTML)
	if !strings.Contains(html, `href="/your-security"`) {
		t.Errorf("HTML missing rewritten link /your-security: %s", html)
	}
	if !strings.Contains(html, `href="/connecting-a-phone#qr"`) {
		t.Errorf("HTML missing rewritten link /connecting-a-phone#qr: %s", html)
	}
	if !strings.Contains(html, `href="https://github.com/arthursyberg/OllinOne"`) {
		t.Errorf("HTML altered external https link: %s", html)
	}
}

func TestParsePage_RejectsMissingFrontmatterFields(t *testing.T) {
	src := []byte(`---
title: Incomplete
---

Body.
`)
	if _, err := wiki.ParsePage("incomplete", src); err == nil {
		t.Fatal("expected error for missing group/order/release, got nil")
	}
}

func TestLoadPages_GroupsAndOrdersPages(t *testing.T) {
	fsys := fstest.MapFS{
		"your-apps.md": &fstest.MapFile{Data: []byte("---\ntitle: Your Apps\ngroup: For everyone\norder: 2\nrelease: 2026.12.0\n---\nBody\n")},
		"signing-in.md": &fstest.MapFile{Data: []byte("---\ntitle: Signing in\ngroup: For everyone\norder: 1\nrelease: 2026.12.0\n---\nBody\n")},
		"the-shop.md": &fstest.MapFile{Data: []byte("---\ntitle: The Shop\ngroup: For Admins\norder: 5\nrelease: 2026.12.0\n---\nBody\n")},
	}

	lib, err := wiki.LoadPages(fsys)
	if err != nil {
		t.Fatalf("LoadPages returned unexpected error: %v", err)
	}

	if _, ok := lib.Get("signing-in"); !ok {
		t.Error("expected signing-in to be found")
	}
	if _, ok := lib.Get("nonexistent"); ok {
		t.Error("expected nonexistent to return false")
	}

	groups := lib.Groups()
	if len(groups) != 2 {
		t.Fatalf("len(groups) = %d, want 2", len(groups))
	}
	if groups[0].Name != "For everyone" {
		t.Errorf("groups[0].Name = %q, want %q", groups[0].Name, "For everyone")
	}
	if len(groups[0].Pages) != 2 || groups[0].Pages[0].Slug != "signing-in" || groups[0].Pages[1].Slug != "your-apps" {
		t.Errorf("unexpected order in groups[0]: %+v", groups[0].Pages)
	}
	if groups[1].Name != "For Admins" {
		t.Errorf("groups[1].Name = %q, want %q", groups[1].Name, "For Admins")
	}

	pages := lib.Pages()
	if len(pages) != 3 {
		t.Fatalf("len(pages) = %d, want 3", len(pages))
	}
	if pages[0].Slug != "signing-in" || pages[1].Slug != "your-apps" || pages[2].Slug != "the-shop" {
		t.Errorf("unexpected order in lib.Pages(): %+v", pages)
	}
}
