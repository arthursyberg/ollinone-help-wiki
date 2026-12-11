package server_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
)

type mockAuthCode struct {
	CodeChallenge string
	Nonce         string
	RedirectURI   string
	Subject       string
}

type mockIntrospectionToken struct {
	Active   bool
	ClientID string
}

type mockOIDCProvider struct {
	Server *httptest.Server

	mu                        sync.Mutex
	key                       *rsa.PrivateKey
	signer                    jose.Signer
	clientID                  string
	subject                   string
	authRequests              []url.Values
	codes                     map[string]mockAuthCode
	refreshTokens             map[string]string // token -> subject
	revokedTokens             []string
	refreshCount              int
	tamperNonce               string
	failRefresh               bool
	seq                       int
	introspectionTokens       map[string]mockIntrospectionToken
	introspectCalls           int
	lastIntrospectBasicUser   string
	lastIntrospectBasicPass   string
	lastIntrospectBasicOK     bool
	introspectStatus          int
	introspectRawBody         string
	omitIntrospectionEndpoint bool
	failDiscovery             bool
}

func newMockOIDCProvider(t *testing.T, clientID, subject string) *mockOIDCProvider {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa.GenerateKey: %v", err)
	}
	jwk := jose.JSONWebKey{
		Key:       key,
		KeyID:     "test-key-1",
		Algorithm: string(jose.RS256),
		Use:       "sig",
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: jwk}, (&jose.SignerOptions{}).WithType("JWT"))
	if err != nil {
		t.Fatalf("jose.NewSigner: %v", err)
	}

	p := &mockOIDCProvider{
		key:                 key,
		signer:              signer,
		clientID:            clientID,
		subject:             subject,
		codes:               make(map[string]mockAuthCode),
		refreshTokens:       make(map[string]string),
		introspectionTokens: make(map[string]mockIntrospectionToken),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", p.handleDiscovery)
	mux.HandleFunc("GET /jwks", p.handleJWKS)
	mux.HandleFunc("GET /authorize", p.handleAuthorize)
	mux.HandleFunc("POST /token", p.handleToken)
	mux.HandleFunc("POST /revoke", p.handleRevoke)
	mux.HandleFunc("POST /introspect", p.handleIntrospect)

	p.Server = httptest.NewServer(mux)
	t.Cleanup(p.Server.Close)
	return p
}

func (p *mockOIDCProvider) handleDiscovery(w http.ResponseWriter, _ *http.Request) {
	p.mu.Lock()
	fail := p.failDiscovery
	omitIntrospect := p.omitIntrospectionEndpoint
	p.mu.Unlock()
	if fail {
		http.Error(w, "discovery failed", http.StatusInternalServerError)
		return
	}

	doc := map[string]any{
		"issuer":                                p.Server.URL,
		"authorization_endpoint":                p.Server.URL + "/authorize",
		"token_endpoint":                        p.Server.URL + "/token",
		"jwks_uri":                              p.Server.URL + "/jwks",
		"revocation_endpoint":                   p.Server.URL + "/revoke",
		"response_types_supported":              []string{"code"},
		"subject_types_supported":               []string{"public"},
		"id_token_signing_alg_values_supported": []string{"RS256"},
		"code_challenge_methods_supported":      []string{"S256"},
		"scopes_supported":                      []string{"openid", "profile", "offline_access"},
	}
	if !omitIntrospect {
		doc["introspection_endpoint"] = p.Server.URL + "/introspect"
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(doc)
}

func (p *mockOIDCProvider) handleJWKS(w http.ResponseWriter, _ *http.Request) {
	pub := jose.JSONWebKey{
		Key:       &p.key.PublicKey,
		KeyID:     "test-key-1",
		Algorithm: string(jose.RS256),
		Use:       "sig",
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{pub}})
}

func (p *mockOIDCProvider) handleAuthorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	p.mu.Lock()
	p.authRequests = append(p.authRequests, q)
	p.seq++
	code := "code-" + string(rune('a'+p.seq))
	p.codes[code] = mockAuthCode{
		CodeChallenge: q.Get("code_challenge"),
		Nonce:         q.Get("nonce"),
		RedirectURI:   q.Get("redirect_uri"),
		Subject:       p.subject,
	}
	p.mu.Unlock()

	if q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" {
		http.Error(w, "missing S256 PKCE", http.StatusBadRequest)
		return
	}

	redir, _ := url.Parse(q.Get("redirect_uri"))
	rq := redir.Query()
	rq.Set("code", code)
	rq.Set("state", q.Get("state"))
	redir.RawQuery = rq.Encode()
	http.Redirect(w, r, redir.String(), http.StatusFound)
}

func (p *mockOIDCProvider) handleToken(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	switch r.Form.Get("grant_type") {
	case "authorization_code":
		code := r.Form.Get("code")
		entry, ok := p.codes[code]
		if !ok {
			writeOAuthError(w, "invalid_grant")
			return
		}
		delete(p.codes, code)

		verifier := r.Form.Get("code_verifier")
		sum := sha256.Sum256([]byte(verifier))
		challenge := base64.RawURLEncoding.EncodeToString(sum[:])
		if challenge != entry.CodeChallenge {
			writeOAuthError(w, "invalid_grant")
			return
		}

		nonce := entry.Nonce
		if p.tamperNonce != "" {
			nonce = p.tamperNonce
		}
		idToken := p.signIDToken(entry.Subject, nonce)
		p.seq++
		rt := "rt-" + string(rune('a'+p.seq))
		p.refreshTokens[rt] = entry.Subject

		writeTokenResponse(w, idToken, rt)

	case "refresh_token":
		rt := r.Form.Get("refresh_token")
		sub, ok := p.refreshTokens[rt]
		if !ok || p.failRefresh {
			writeOAuthError(w, "invalid_grant")
			return
		}
		// Single-use refresh token rotation.
		delete(p.refreshTokens, rt)
		p.refreshCount++
		p.seq++
		newRT := "rt-" + string(rune('a'+p.seq))
		p.refreshTokens[newRT] = sub
		idToken := p.signIDToken(sub, "")
		writeTokenResponse(w, idToken, newRT)

	default:
		writeOAuthError(w, "unsupported_grant_type")
	}
}

func (p *mockOIDCProvider) handleRevoke(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	token := r.Form.Get("token")
	p.mu.Lock()
	delete(p.refreshTokens, token)
	p.revokedTokens = append(p.revokedTokens, token)
	p.mu.Unlock()
	w.WriteHeader(http.StatusOK)
}

func (p *mockOIDCProvider) handleIntrospect(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	user, pass, ok := r.BasicAuth()
	token := r.Form.Get("token")

	p.mu.Lock()
	p.introspectCalls++
	p.lastIntrospectBasicUser = user
	p.lastIntrospectBasicPass = pass
	p.lastIntrospectBasicOK = ok
	status := p.introspectStatus
	rawBody := p.introspectRawBody
	entry, found := p.introspectionTokens[token]
	p.mu.Unlock()

	if status != 0 {
		w.WriteHeader(status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if rawBody != "" {
		_, _ = w.Write([]byte(rawBody))
		return
	}
	if !found || !entry.Active {
		_ = json.NewEncoder(w).Encode(map[string]any{"active": false})
		return
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"active":    true,
		"client_id": entry.ClientID,
	})
}

func (p *mockOIDCProvider) signIDToken(sub, nonce string) string {
	now := time.Now()
	claims := map[string]any{
		"iss": p.Server.URL,
		"sub": sub,
		"aud": p.clientID,
		"iat": now.Unix(),
		"exp": now.Add(15 * time.Minute).Unix(),
	}
	if nonce != "" {
		claims["nonce"] = nonce
	}
	payload, _ := json.Marshal(claims)
	jws, err := p.signer.Sign(payload)
	if err != nil {
		panic(err)
	}
	compact, err := jws.CompactSerialize()
	if err != nil {
		panic(err)
	}
	return compact
}

func writeOAuthError(w http.ResponseWriter, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": code})
}

func writeTokenResponse(w http.ResponseWriter, idToken, refreshToken string) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"access_token":  "at-" + refreshToken,
		"token_type":    "Bearer",
		"expires_in":    900,
		"refresh_token": refreshToken,
		"id_token":      idToken,
	})
}
