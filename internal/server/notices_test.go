package server_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/arthursyberg/ollinone-help-wiki/internal/server"
)

func newNoticeTestServer(t *testing.T) (http.Handler, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate ed25519 key: %v", err)
	}
	h := server.New(testLibrary(t), server.Config{
		OIDCClientID: "fyi.ollinone.helpwiki",
		SessionKey:   "test-session-key",
		NoticeKey:    base64.StdEncoding.EncodeToString(pub),
	})
	return h, priv
}

func signedNoticeRequest(priv ed25519.PrivateKey, body string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/ollinone/notices", strings.NewReader(body))
	sig := ed25519.Sign(priv, []byte(body))
	req.Header.Set("OllinOne-Signature", base64.StdEncoding.EncodeToString(sig))
	return req
}

func TestNoticesValidUserDeleted(t *testing.T) {
	h, priv := newNoticeTestServer(t)
	body := `{"id":"notice-1","type":"user.deleted","app":"fyi.ollinone.helpwiki","subject":"user-123"}`
	req := signedNoticeRequest(priv, body)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("POST /ollinone/notices status = %d, want %d (body=%s)", rec.Code, http.StatusNoContent, rec.Body.String())
	}
}

func TestNoticesRepeatedUserDeleted(t *testing.T) {
	h, priv := newNoticeTestServer(t)
	body := `{"id":"notice-1","type":"user.deleted","app":"fyi.ollinone.helpwiki","subject":"user-123"}`

	for i := range 2 {
		req := signedNoticeRequest(priv, body)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("attempt %d: POST /ollinone/notices status = %d, want %d", i+1, rec.Code, http.StatusNoContent)
		}
	}
}

func TestNoticesUnknownTypeReturns204(t *testing.T) {
	h, priv := newNoticeTestServer(t)
	body := `{"id":"notice-2","type":"app.something_new","app":"fyi.ollinone.helpwiki","subject":"user-123"}`
	req := signedNoticeRequest(priv, body)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("POST /ollinone/notices unknown type status = %d, want %d", rec.Code, http.StatusNoContent)
	}
}

func TestNoticesBadSignatureReturns401(t *testing.T) {
	h, priv := newNoticeTestServer(t)
	_, otherPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate other ed25519 key: %v", err)
	}
	body := `{"id":"notice-3","type":"user.deleted","app":"fyi.ollinone.helpwiki","subject":"user-123"}`

	cases := []struct {
		name string
		req  func() *http.Request
	}{
		{
			name: "missing header",
			req: func() *http.Request {
				return httptest.NewRequest(http.MethodPost, "/ollinone/notices", strings.NewReader(body))
			},
		},
		{
			name: "invalid base64",
			req: func() *http.Request {
				req := httptest.NewRequest(http.MethodPost, "/ollinone/notices", strings.NewReader(body))
				req.Header.Set("OllinOne-Signature", "not-base64!!!")
				return req
			},
		},
		{
			name: "wrong key",
			req: func() *http.Request {
				return signedNoticeRequest(otherPriv, body)
			},
		},
		{
			name: "tampered body",
			req: func() *http.Request {
				req := signedNoticeRequest(priv, body)
				req.Body = httptest.NewRequest(http.MethodPost, "/ollinone/notices", strings.NewReader(strings.ReplaceAll(body, "user-123", "user-999"))).Body
				return req
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, tc.req())
			if rec.Code != http.StatusUnauthorized {
				t.Errorf("%s: status = %d, want %d", tc.name, rec.Code, http.StatusUnauthorized)
			}
		})
	}
}

func TestNoticesOversizedBodyRejected(t *testing.T) {
	h, priv := newNoticeTestServer(t)
	oversized := strings.Repeat("a", (64<<10)+1)
	req := signedNoticeRequest(priv, oversized)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized notice status = %d, want %d", rec.Code, http.StatusRequestEntityTooLarge)
	}
}

func TestNoticesWrongAppReturns400(t *testing.T) {
	h, priv := newNoticeTestServer(t)
	for _, body := range []string{
		`{"id":"notice-4","type":"user.deleted","app":"fyi.ollinone.other","subject":"user-123"}`,
		`{"id":"notice-5","type":"user.deleted","app":"","subject":"user-123"}`,
		`{not-json`,
	} {
		req := signedNoticeRequest(priv, body)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("body %q: status = %d, want %d", body, rec.Code, http.StatusBadRequest)
		}
	}
}
