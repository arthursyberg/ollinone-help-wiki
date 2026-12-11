package server

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

const maxNoticeBodyBytes = 64 << 10

type noticePayload struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	App     string `json:"app"`
	Subject string `json:"subject"`
}

func handleNotices(cfg Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxNoticeBodyBytes))
		if err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				http.Error(w, "notice body too large", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}

		if !verifyNoticeSignature(cfg.NoticeKey, body, r.Header.Get("OllinOne-Signature")) {
			http.Error(w, "invalid signature", http.StatusUnauthorized)
			return
		}

		var n noticePayload
		if err := json.Unmarshal(body, &n); err != nil {
			http.Error(w, "invalid notice JSON", http.StatusBadRequest)
			return
		}

		if n.App == "" || n.App != cfg.OIDCClientID {
			http.Error(w, "notice app mismatch", http.StatusBadRequest)
			return
		}

		if n.Type != "user.deleted" {
			// Ignore unknown notice types, but acknowledge them with 204 so the Hub stops retrying.
			w.WriteHeader(http.StatusNoContent)
			return
		}

		// Help Wiki stores no User data, so there is nothing to erase.
		// An App with stored User data would erase everything belonging to n.Subject here
		// (idempotently, because the Hub may deliver the same notice more than once).
		w.WriteHeader(http.StatusNoContent)
	}
}

func verifyNoticeSignature(encodedKey string, body []byte, encodedSig string) bool {
	if encodedKey == "" || encodedSig == "" {
		return false
	}
	key, err := base64.StdEncoding.DecodeString(encodedKey)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return false
	}
	sig, err := base64.StdEncoding.DecodeString(encodedSig)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return false
	}
	return ed25519.Verify(ed25519.PublicKey(key), body, sig)
}
