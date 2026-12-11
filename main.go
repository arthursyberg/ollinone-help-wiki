package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/arthursyberg/ollinone-help-wiki/internal/server"
	"github.com/arthursyberg/ollinone-help-wiki/internal/wiki"
)

//go:embed pages/*.md
var embeddedPages embed.FS

func newAppHandler() (http.Handler, error) {
	sub, err := fs.Sub(embeddedPages, "pages")
	if err != nil {
		return nil, err
	}
	lib, err := wiki.LoadPages(sub)
	if err != nil {
		return nil, err
	}
	return server.New(lib), nil
}

func main() {
	handler, err := newAppHandler()
	if err != nil {
		log.Fatalf("load help pages: %v", err)
	}

	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("listening on %s", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
