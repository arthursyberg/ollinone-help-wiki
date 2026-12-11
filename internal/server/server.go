// Package server provides the HTTP handler for the Help Wiki App.
package server

import (
	"bytes"
	"embed"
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

// New returns an http.Handler serving /healthz, OIDC sign-in/out routes, /, and /<slug>.
func New(lib *wiki.Library, cfg Config) http.Handler {
	auth := newAuthManager(cfg)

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
