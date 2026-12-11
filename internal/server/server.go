// Package server provides the HTTP handler for the Help Wiki App.
package server

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strings"

	"github.com/arthursyberg/ollinone-help-wiki/internal/wiki"
)

//go:embed templates/*.html style.css
var assets embed.FS

var (
	styleCSS     = mustReadAsset("style.css")
	contentsTpl  = mustParseTemplate("templates/contents.html")
	pageTpl      = mustParseTemplate("templates/page.html")
	loggedOutTpl = mustParseTemplate("templates/logged_out.html")
)

func mustReadAsset(name string) template.CSS {
	data, err := assets.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return template.CSS(data)
}

func mustParseTemplate(name string) *template.Template {
	data, err := assets.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return template.Must(template.New(name).Parse(string(data)))
}

// New returns an http.Handler serving /healthz, OIDC sign-in/out routes, /phone/pages, /, and /<slug>.
func New(lib *wiki.Library, cfg Config) http.Handler {
	auth := newAuthManager(cfg)
	phonePayload, phoneETag := buildPhonePagesPayload(lib)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("GET /login", auth.handleLogin)
	mux.HandleFunc("GET /auth/callback", auth.handleCallback)
	mux.HandleFunc("POST /logout", func(w http.ResponseWriter, r *http.Request) {
		auth.handleLogout(w, r)
		renderHTML(w, loggedOutTpl, struct {
			CSS template.CSS
		}{
			CSS: styleCSS,
		})
	})
	mux.HandleFunc("POST /ollinone/notices", handleNotices(cfg))

	mux.HandleFunc("GET /phone/pages", func(w http.ResponseWriter, r *http.Request) {
		token, ok := extractBearerToken(r)
		if !ok || !auth.introspectSisterAppToken(r.Context(), token) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("ETag", phoneETag)
		if ifNoneMatchMatches(r.Header.Get("If-None-Match"), phoneETag) {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(phonePayload)
	})

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := auth.requireSession(w, r); !ok {
			return
		}

		if r.URL.Path == "/" {
			renderHTML(w, contentsTpl, struct {
				CSS    template.CSS
				Groups []wiki.Group
			}{
				CSS:    styleCSS,
				Groups: lib.Groups(),
			})
			return
		}

		slug := strings.TrimPrefix(r.URL.Path, "/")
		if slug == "" || strings.Contains(slug, "/") {
			http.NotFound(w, r)
			return
		}

		page, ok := lib.Get(slug)
		if !ok {
			http.NotFound(w, r)
			return
		}

		renderHTML(w, pageTpl, struct {
			CSS  template.CSS
			Page wiki.HelpPage
		}{
			CSS:  styleCSS,
			Page: page,
		})
	})

	return mux
}

func renderHTML(w http.ResponseWriter, tpl *template.Template, data any) {
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, data); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = buf.WriteTo(w)
}

type phonePageJSON struct {
	Slug     string `json:"slug"`
	Title    string `json:"title"`
	Group    string `json:"group"`
	Order    int    `json:"order"`
	Release  string `json:"release"`
	Markdown string `json:"markdown"`
}

func buildPhonePagesPayload(lib *wiki.Library) ([]byte, string) {
	srcPages := lib.Pages()
	pages := make([]phonePageJSON, len(srcPages))
	for i, p := range srcPages {
		pages[i] = phonePageJSON{
			Slug:     p.Slug,
			Title:    p.Title,
			Group:    p.Group,
			Order:    p.Order,
			Release:  p.Release,
			Markdown: p.Markdown,
		}
	}
	payload, err := json.Marshal(struct {
		Pages []phonePageJSON `json:"pages"`
	}{
		Pages: pages,
	})
	if err != nil {
		panic(err)
	}
	sum := sha256.Sum256(payload)
	return payload, fmt.Sprintf("%q", hex.EncodeToString(sum[:]))
}

func ifNoneMatchMatches(header, etag string) bool {
	if header == "" {
		return false
	}
	for part := range strings.SplitSeq(header, ",") {
		tag := strings.TrimSpace(part)
		if tag == "*" || tag == etag || strings.TrimPrefix(tag, "W/") == etag {
			return true
		}
	}
	return false
}
