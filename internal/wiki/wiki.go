// Package wiki loads, parses, and renders Help Pages from Markdown documents.
package wiki

import (
	"bytes"
	"cmp"
	"fmt"
	"html/template"
	"io/fs"
	"slices"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"gopkg.in/yaml.v3"
)

var md = goldmark.New(
	goldmark.WithParserOptions(
		parser.WithASTTransformers(
			util.Prioritized(&linkRewriter{}, 500),
		),
	),
)

type linkRewriter struct{}

func (r *linkRewriter) Transform(node *ast.Document, _ text.Reader, _ parser.Context) {
	_ = ast.Walk(node, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		if link, ok := n.(*ast.Link); ok {
			link.Destination = rewriteLinkDestination(link.Destination)
		}
		return ast.WalkContinue, nil
	})
}

func rewriteLinkDestination(dest []byte) []byte {
	s := string(dest)
	if strings.Contains(s, "://") || strings.HasPrefix(s, "/") || strings.HasPrefix(s, "#") {
		return dest
	}
	base, frag, hasFrag := strings.Cut(s, "#")
	base = strings.TrimPrefix(base, "./")
	if !strings.HasSuffix(base, ".md") || strings.Contains(base, "/") {
		return dest
	}
	slug := strings.TrimSuffix(base, ".md")
	if hasFrag {
		return []byte("/" + slug + "#" + frag)
	}
	return []byte("/" + slug)
}

// HelpPage represents a single parsed and rendered Help Page.
type HelpPage struct {
	Slug     string
	Title    string
	Group    string
	Order    int
	Release  string
	Markdown string
	HTML     template.HTML
}

// Group holds an ordered list of Help Pages sharing the same group label.
type Group struct {
	Name  string
	Pages []HelpPage
}

// Library stores all loaded Help Pages indexed by slug and grouped for contents display.
type Library struct {
	bySlug map[string]HelpPage
	groups []Group
}

// LoadPages reads all flat .md files in fsys and returns an indexed Library.
func LoadPages(fsys fs.FS) (*Library, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("read pages dir: %w", err)
	}

	bySlug := make(map[string]HelpPage)
	byGroup := make(map[string][]HelpPage)

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		slug := strings.TrimSuffix(entry.Name(), ".md")
		data, err := fs.ReadFile(fsys, entry.Name())
		if err != nil {
			return nil, fmt.Errorf("read page %q: %w", entry.Name(), err)
		}
		page, err := ParsePage(slug, data)
		if err != nil {
			return nil, err
		}
		bySlug[slug] = page
		byGroup[page.Group] = append(byGroup[page.Group], page)
	}

	groups := make([]Group, 0, len(byGroup))
	for name, pages := range byGroup {
		slices.SortFunc(pages, func(a, b HelpPage) int {
			if c := cmp.Compare(a.Order, b.Order); c != 0 {
				return c
			}
			return cmp.Compare(a.Slug, b.Slug)
		})
		groups = append(groups, Group{Name: name, Pages: pages})
	}
	slices.SortFunc(groups, func(a, b Group) int {
		if c := cmp.Compare(a.Pages[0].Order, b.Pages[0].Order); c != 0 {
			return c
		}
		return cmp.Compare(a.Name, b.Name)
	})

	return &Library{bySlug: bySlug, groups: groups}, nil
}

// Get returns the Help Page for slug, or false if not found.
func (l *Library) Get(slug string) (HelpPage, bool) {
	p, ok := l.bySlug[slug]
	return p, ok
}

// Groups returns all Help Pages grouped and ordered for the contents page.
func (l *Library) Groups() []Group {
	return l.groups
}

// Pages returns all Help Pages in deterministic group and page order.
func (l *Library) Pages() []HelpPage {
	pages := make([]HelpPage, 0, len(l.bySlug))
	for _, g := range l.groups {
		pages = append(pages, g.Pages...)
	}
	return pages
}

type frontmatter struct {
	Title   string `yaml:"title"`
	Group   string `yaml:"group"`
	Order   int    `yaml:"order"`
	Release string `yaml:"release"`
}

// ParsePage parses YAML frontmatter and Markdown content for a Help Page.
func ParsePage(slug string, src []byte) (HelpPage, error) {
	fmBytes, body, err := splitFrontmatter(src)
	if err != nil {
		return HelpPage{}, fmt.Errorf("page %q: %w", slug, err)
	}

	var fm frontmatter
	if err := yaml.Unmarshal(fmBytes, &fm); err != nil {
		return HelpPage{}, fmt.Errorf("page %q: invalid frontmatter: %w", slug, err)
	}
	if fm.Title == "" || fm.Group == "" || fm.Release == "" || fm.Order <= 0 {
		return HelpPage{}, fmt.Errorf("page %q: frontmatter requires title, group, positive order, and release", slug)
	}

	var buf bytes.Buffer
	if err := md.Convert(body, &buf); err != nil {
		return HelpPage{}, fmt.Errorf("page %q: render markdown: %w", slug, err)
	}

	return HelpPage{
		Slug:     slug,
		Title:    fm.Title,
		Group:    fm.Group,
		Order:    fm.Order,
		Release:  fm.Release,
		Markdown: string(body),
		HTML:     template.HTML(buf.String()),
	}, nil
}

func splitFrontmatter(src []byte) ([]byte, []byte, error) {
	const delim = "---\n"
	normalized := bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))
	if !bytes.HasPrefix(normalized, []byte(delim)) {
		return nil, nil, fmt.Errorf("missing opening frontmatter delimiter")
	}
	rest := normalized[len(delim):]
	idx := bytes.Index(rest, []byte("\n---\n"))
	if idx < 0 {
		return nil, nil, fmt.Errorf("missing closing frontmatter delimiter")
	}
	return rest[:idx], rest[idx+len("\n---\n"):], nil
}
