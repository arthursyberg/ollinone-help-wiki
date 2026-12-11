package server

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/zitadel/oidc/v3/pkg/client/rp"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"golang.org/x/oauth2"
)

const (
	authCookieName    = "__Host-helpwiki_auth"
	sessionCookieName = "__Host-helpwiki_session"

	sisterAppClientID = "phone:fyi.ollinone.helpwiki"

	authCookieTTL             = 10 * time.Minute
	defaultSessionTokenWindow = 15 * time.Minute
	sessionCookieTTL          = 30 * 24 * time.Hour
)

// sessionTokenWindowOverride can be set via -ldflags -X in integration test
// builds to shorten the 15-minute token renewal window.
var sessionTokenWindowOverride string

func resolveSessionTokenWindow() time.Duration {
	if sessionTokenWindowOverride == "" {
		return defaultSessionTokenWindow
	}
	d, err := time.ParseDuration(sessionTokenWindowOverride)
	if err != nil || d <= 0 {
		return defaultSessionTokenWindow
	}
	return d
}

var defaultHTTPClient = &http.Client{Timeout: 10 * time.Second}

type nonceContextKey struct{}

var oidcScopes = []string{"openid", "profile", "offline_access"}

// Config configures OIDC sign-in and stateless encrypted cookie sessions.
type Config struct {
	OIDCIssuer       string
	OIDCDiscoveryURL string
	OIDCClientID     string
	OIDCClientSecret string
	OIDCRedirectURI  string
	SessionKey       string
	NoticeKey        string
	HTTPClient       *http.Client
	Now              func() time.Time
}

type sessionData struct {
	Subject      string `json:"sub"`
	RefreshToken string `json:"rt"`
	ExpiresAt    int64  `json:"exp"`
}

type authStateData struct {
	State        string `json:"state"`
	Nonce        string `json:"nonce"`
	CodeVerifier string `json:"cv"`
	ReturnTo     string `json:"rt"`
	ExpiresAt    int64  `json:"exp"`
}

type authManager struct {
	cfg          Config
	sessionCodec *cookieCodec
	authCodec    *cookieCodec
	now          func() time.Time
	tokenWindow  time.Duration

	mu                    sync.Mutex
	rps                   map[string]rp.RelyingParty
	introspectionEndpoint string
}

func newAuthManager(cfg Config) *authManager {
	secret := resolveSessionSecret(cfg.SessionKey)
	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	return &authManager{
		cfg:          cfg,
		sessionCodec: newCookieCodec(secret, "help-wiki-session-v1"),
		authCodec:    newCookieCodec(secret, "help-wiki-auth-state-v1"),
		now:          nowFn,
		tokenWindow:  resolveSessionTokenWindow(),
		rps:          make(map[string]rp.RelyingParty),
	}
}

func (m *authManager) redirectURI(r *http.Request) string {
	if m.cfg.OIDCRedirectURI != "" {
		return m.cfg.OIDCRedirectURI
	}
	scheme := "https"
	if proto := r.Header.Get("X-Forwarded-Proto"); proto != "" {
		scheme = proto
	} else if r.TLS == nil && (strings.HasPrefix(r.Host, "127.0.0.1") || strings.HasPrefix(r.Host, "localhost")) {
		scheme = "http"
	}
	return scheme + "://" + r.Host + "/auth/callback"
}

func (m *authManager) getRP(ctx context.Context, redirectURI string) (rp.RelyingParty, error) {
	if m.cfg.OIDCDiscoveryURL == "" {
		return nil, errors.New("OLLINONE_OIDC_DISCOVERY_URL is not configured")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if existing, ok := m.rps[redirectURI]; ok {
		return existing, nil
	}

	var opts []rp.Option
	discoveryURL := strings.TrimRight(m.cfg.OIDCDiscoveryURL, "/")
	if !strings.HasSuffix(discoveryURL, "/.well-known/openid-configuration") {
		discoveryURL += "/.well-known/openid-configuration"
	}
	issuer := strings.TrimRight(m.cfg.OIDCIssuer, "/")
	if issuer == "" {
		issuer = strings.TrimSuffix(discoveryURL, "/.well-known/openid-configuration")
	}
	opts = append(opts, rp.WithCustomDiscoveryUrl(discoveryURL))
	if m.cfg.HTTPClient != nil {
		opts = append(opts, rp.WithHTTPClient(m.cfg.HTTPClient))
	}
	opts = append(opts, rp.WithVerifierOpts(rp.WithNonce(func(ctx context.Context) string {
		v, _ := ctx.Value(nonceContextKey{}).(string)
		return v
	})))

	created, err := rp.NewRelyingPartyOIDC(
		ctx,
		issuer,
		m.cfg.OIDCClientID,
		m.cfg.OIDCClientSecret,
		redirectURI,
		oidcScopes,
		opts...,
	)
	if err != nil {
		return nil, err
	}
	m.rps[redirectURI] = created
	return created, nil
}

func (m *authManager) httpClient() *http.Client {
	if m.cfg.HTTPClient != nil {
		return m.cfg.HTTPClient
	}
	return defaultHTTPClient
}

func (m *authManager) getIntrospectionEndpoint(ctx context.Context) (string, error) {
	if m.cfg.OIDCDiscoveryURL == "" {
		return "", errors.New("OLLINONE_OIDC_DISCOVERY_URL is not configured")
	}

	m.mu.Lock()
	if m.introspectionEndpoint != "" {
		ep := m.introspectionEndpoint
		m.mu.Unlock()
		return ep, nil
	}
	m.mu.Unlock()

	discoveryURL := strings.TrimRight(m.cfg.OIDCDiscoveryURL, "/") + "/.well-known/openid-configuration"
	if strings.HasSuffix(m.cfg.OIDCDiscoveryURL, "/.well-known/openid-configuration") {
		discoveryURL = m.cfg.OIDCDiscoveryURL
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, discoveryURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := m.httpClient().Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", errors.New("oidc discovery returned non-200 status")
	}

	var doc struct {
		IntrospectionEndpoint string `json:"introspection_endpoint"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&doc); err != nil {
		return "", err
	}
	if doc.IntrospectionEndpoint == "" {
		return "", errors.New("oidc discovery missing introspection_endpoint")
	}

	m.mu.Lock()
	m.introspectionEndpoint = doc.IntrospectionEndpoint
	m.mu.Unlock()
	return doc.IntrospectionEndpoint, nil
}

func (m *authManager) introspectSisterAppToken(ctx context.Context, token string) bool {
	endpoint, err := m.getIntrospectionEndpoint(ctx)
	if err != nil {
		return false
	}

	form := url.Values{"token": {token}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return false
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(m.cfg.OIDCClientID, m.cfg.OIDCClientSecret)

	resp, err := m.httpClient().Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}

	var result struct {
		Active   bool   `json:"active"`
		ClientID string `json:"client_id"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result); err != nil {
		return false
	}
	return result.Active && result.ClientID == sisterAppClientID
}

func extractBearerToken(r *http.Request) (string, bool) {
	scheme, rest, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	token := strings.TrimSpace(rest)
	if token == "" {
		return "", false
	}
	return token, true
}

func (m *authManager) handleLogin(w http.ResponseWriter, r *http.Request) {
	rpClient, err := m.getRP(r.Context(), m.redirectURI(r))
	if err != nil {
		log.Printf("oidc rp init failed on /login: %v", err)
		http.Error(w, "sign-in unavailable", http.StatusBadGateway)
		return
	}

	state, err := randomToken(32)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	nonce, err := randomToken(32)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	codeVerifier, err := randomToken(32)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	authState := authStateData{
		State:        state,
		Nonce:        nonce,
		CodeVerifier: codeVerifier,
		ReturnTo:     validateReturnTo(r.URL.Query().Get("return_to")),
		ExpiresAt:    m.now().Add(authCookieTTL).Unix(),
	}
	sealed, err := m.authCodec.seal(authState)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	setHostCookie(w, authCookieName, sealed, int(authCookieTTL.Seconds()))
	challenge := oidc.NewSHACodeChallenge(codeVerifier)
	authURL := rp.AuthURL(
		state,
		rpClient,
		rp.WithCodeChallenge(challenge),
		func() []oauth2.AuthCodeOption {
			return []oauth2.AuthCodeOption{oauth2.SetAuthURLParam("nonce", nonce)}
		},
	)
	http.Redirect(w, r, authURL, http.StatusFound)
}

func (m *authManager) handleCallback(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(authCookieName)
	clearHostCookie(w, authCookieName)
	if err != nil {
		http.Error(w, "missing sign-in state", http.StatusBadRequest)
		return
	}

	var authState authStateData
	if err := m.authCodec.open(c.Value, &authState); err != nil {
		http.Error(w, "invalid sign-in state", http.StatusBadRequest)
		return
	}
	if m.now().Unix() > authState.ExpiresAt {
		http.Error(w, "sign-in state expired", http.StatusBadRequest)
		return
	}

	if r.URL.Query().Get("error") != "" {
		http.Error(w, "sign-in refused", http.StatusUnauthorized)
		return
	}

	state := r.URL.Query().Get("state")
	code := r.URL.Query().Get("code")
	if code == "" || !constantTimeEqual(state, authState.State) {
		http.Error(w, "invalid sign-in state", http.StatusBadRequest)
		return
	}

	rpClient, err := m.getRP(r.Context(), m.redirectURI(r))
	if err != nil {
		log.Printf("oidc rp init failed on /auth/callback: %v", err)
		http.Error(w, "sign-in unavailable", http.StatusBadGateway)
		return
	}

	exchangeCtx := context.WithValue(r.Context(), nonceContextKey{}, authState.Nonce)
	tokens, err := rp.CodeExchange[*oidc.IDTokenClaims](
		exchangeCtx,
		code,
		rpClient,
		rp.WithCodeVerifier(authState.CodeVerifier),
	)
	if err != nil || tokens == nil || tokens.IDTokenClaims == nil || tokens.IDTokenClaims.Subject == "" {
		if err != nil {
			log.Printf("oidc code exchange failed: %v", err)
		}
		http.Error(w, "sign-in verification failed", http.StatusUnauthorized)
		return
	}
	if !constantTimeEqual(tokens.IDTokenClaims.Nonce, authState.Nonce) {
		http.Error(w, "invalid sign-in nonce", http.StatusUnauthorized)
		return
	}

	sess := sessionData{
		Subject:      tokens.IDTokenClaims.Subject,
		RefreshToken: tokens.RefreshToken,
		ExpiresAt:    m.now().Add(m.tokenWindow).Unix(),
	}
	if err := m.writeSessionCookie(w, sess); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, validateReturnTo(authState.ReturnTo), http.StatusFound)
}

func (m *authManager) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookieName); err == nil {
		var sess sessionData
		if err := m.sessionCodec.open(c.Value, &sess); err == nil && sess.RefreshToken != "" {
			if rpClient, err := m.getRP(r.Context(), m.redirectURI(r)); err == nil {
				_ = rp.RevokeToken(r.Context(), rpClient, sess.RefreshToken, "refresh_token")
			}
		}
	}
	clearHostCookie(w, sessionCookieName)
}

func (m *authManager) writeSessionCookie(w http.ResponseWriter, sess sessionData) error {
	sealed, err := m.sessionCodec.seal(sess)
	if err != nil {
		return err
	}
	setHostCookie(w, sessionCookieName, sealed, int(sessionCookieTTL.Seconds()))
	return nil
}

func (m *authManager) requireSession(w http.ResponseWriter, r *http.Request) (sessionData, bool) {
	c, err := r.Cookie(sessionCookieName)
	if err != nil {
		http.Redirect(w, r, loginRedirectURL(r), http.StatusFound)
		return sessionData{}, false
	}
	var sess sessionData
	if err := m.sessionCodec.open(c.Value, &sess); err != nil || sess.Subject == "" {
		clearHostCookie(w, sessionCookieName)
		http.Redirect(w, r, loginRedirectURL(r), http.StatusFound)
		return sessionData{}, false
	}

	if m.now().Unix() >= sess.ExpiresAt {
		refreshed, ok := m.refreshSession(r, sess)
		if !ok {
			clearHostCookie(w, sessionCookieName)
			http.Redirect(w, r, loginRedirectURL(r), http.StatusFound)
			return sessionData{}, false
		}
		if err := m.writeSessionCookie(w, refreshed); err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return sessionData{}, false
		}
		return refreshed, true
	}

	return sess, true
}

func (m *authManager) refreshSession(r *http.Request, sess sessionData) (sessionData, bool) {
	if sess.RefreshToken == "" {
		return sessionData{}, false
	}
	rpClient, err := m.getRP(r.Context(), m.redirectURI(r))
	if err != nil {
		return sessionData{}, false
	}
	tokens, err := rp.RefreshTokens[*oidc.IDTokenClaims](r.Context(), rpClient, sess.RefreshToken, "", "")
	if err != nil || tokens == nil {
		return sessionData{}, false
	}
	if tokens.RefreshToken != "" {
		sess.RefreshToken = tokens.RefreshToken
	}
	if tokens.IDTokenClaims != nil && tokens.IDTokenClaims.Subject != "" {
		sess.Subject = tokens.IDTokenClaims.Subject
	}
	sess.ExpiresAt = m.now().Add(m.tokenWindow).Unix()
	return sess, true
}

type cookieCodec struct {
	aead cipher.AEAD
}

func newCookieCodec(secret, info string) *cookieCodec {
	key, err := hkdf.Key(sha256.New, []byte(secret), nil, info, 32)
	if err != nil {
		panic(err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		panic(err)
	}
	return &cookieCodec{aead: aead}
}

func (c *cookieCodec) seal(v any) (string, error) {
	plaintext, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := c.aead.Seal(nonce, nonce, plaintext, nil)
	return base64.RawURLEncoding.EncodeToString(ciphertext), nil
}

func (c *cookieCodec) open(value string, dst any) error {
	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return err
	}
	nonceSize := c.aead.NonceSize()
	if len(raw) < nonceSize {
		return errors.New("ciphertext too short")
	}
	plaintext, err := c.aead.Open(nil, raw[:nonceSize], raw[nonceSize:], nil)
	if err != nil {
		return err
	}
	return json.Unmarshal(plaintext, dst)
}

func resolveSessionSecret(configured string) string {
	if configured != "" {
		return configured
	}
	buf := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, buf); err != nil {
		panic(err)
	}
	log.Printf("warning: OLLINONE_SECRET_SESSION_KEY is not set; using ephemeral session key")
	return base64.RawURLEncoding.EncodeToString(buf)
}

func randomToken(nBytes int) (string, error) {
	buf := make([]byte, nBytes)
	if _, err := io.ReadFull(rand.Reader, buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func constantTimeEqual(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func setHostCookie(w http.ResponseWriter, name, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func clearHostCookie(w http.ResponseWriter, name string) {
	setHostCookie(w, name, "", -1)
}

func loginRedirectURL(r *http.Request) string {
	target := validateReturnTo(r.URL.RequestURI())
	if target == "/" {
		return "/login"
	}
	return "/login?return_to=" + url.QueryEscape(target)
}

func validateReturnTo(raw string) string {
	if raw == "" || !strings.HasPrefix(raw, "/") {
		return "/"
	}
	if strings.HasPrefix(raw, "//") || strings.HasPrefix(raw, `/\`) {
		return "/"
	}
	if strings.ContainsAny(raw, "\r\n\t") {
		return "/"
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "" || u.Host != "" || !strings.HasPrefix(u.Path, "/") {
		return "/"
	}
	return raw
}
