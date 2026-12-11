package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEmbeddedPagesServeCorrectly(t *testing.T) {
	h, err := newAppHandler()
	if err != nil {
		t.Fatalf("newAppHandler: %v", err)
	}

	for _, tc := range []struct {
		path string
		code int
	}{
		{"/healthz", http.StatusOK},
		{"/", http.StatusFound},
		{"/signing-in", http.StatusFound},
		{"/unknown-slug", http.StatusFound},
	} {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tc.code {
			t.Errorf("GET %s status = %d, want %d", tc.path, rec.Code, tc.code)
		}
	}
}
