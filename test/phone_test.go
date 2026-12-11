//go:build integration

package integration

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/arthursyberg/OllinOne/test/integration/harness"
)

// phoneReturn is where the Hub sends a User back to the Sister App. The
// Sister App's own copy is OIDC_REDIRECT_URI in phone/src/auth.ts.
const phoneReturn = "fyi.ollinone.helpwiki.mobile:/signed-in"

// withSisterApp declares the Sister App, which the published manifest leaves
// out until both stores list it.
func withSisterApp(manifest string) string {
	return manifest + `
sisterApp:
  id: fyi.ollinone.helpwiki.mobile
  stores:
    playStore: https://play.google.com/store/apps/details?id=fyi.ollinone.helpwiki.mobile
`
}

// phone is a scripted stand-in for the Sister App once it is signed in.
type phone struct {
	http        *harness.Client
	accessToken string
	appURL      string
	deviceID    int64
}

// signInOnPhone reads the QR code on user's home screen and signs them in on
// a phone, as the Sister App does. user is also the phone's browser, already
// signed in at the Hub.
func signInOnPhone(t *testing.T, hub *harness.Hub, user *harness.Client, device string) *phone {
	t.Helper()
	p := &phone{http: hub.Client(t)}

	r := user.Get("/api/v1/apps")
	wantStatus(t, "the home screen", r, http.StatusOK)
	var home struct {
		Apps []struct {
			ID      string `json:"id"`
			Pairing *struct {
				URI string `json:"uri"`
			} `json:"pairing"`
		} `json:"apps"`
	}
	r.JSON(t, &home)
	var qr url.Values
	for _, a := range home.Apps {
		if a.ID == appID && a.Pairing != nil {
			u, err := url.Parse(a.Pairing.URI)
			if err != nil || u.Scheme != "ollinone" || u.Host != "pair" {
				t.Fatalf("the QR code holds %q, want ollinone://pair?...", a.Pairing.URI)
			}
			qr = u.Query()
		}
	}
	if qr.Get("hub") == "" || qr.Get("app") != appID {
		t.Fatalf("the QR code names Hub %q and App %q", qr.Get("hub"), qr.Get("app"))
	}

	r = p.http.DoURL(http.MethodGet, qr.Get("hub")+"/oidc/.well-known/openid-configuration", nil)
	wantStatus(t, "discovering the Hub", r, http.StatusOK)
	var provider struct {
		Authorize string `json:"authorization_endpoint"`
		Token     string `json:"token_endpoint"`
	}
	r.JSON(t, &provider)

	client, verifier, state := "phone:"+appID, rand.Text()+rand.Text(), rand.Text()
	challenge := sha256.Sum256([]byte(verifier))
	request := openHelpAt(t, user, provider.Authorize+"?"+url.Values{
		"client_id": {client}, "redirect_uri": {phoneReturn}, "response_type": {"code"},
		"scope": {"openid profile offline_access"}, "state": {state}, "device_name": {device},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(challenge[:])}, "code_challenge_method": {"S256"},
	}.Encode(), harness.Domain)

	// The Hub asks the User, by name, whether to sign in on this phone.
	var session struct {
		User struct {
			Username string `json:"username"`
		} `json:"user"`
	}
	user.Get("/api/v1/session").JSON(t, &session)
	r = user.Post("/api/v1/app-sign-in", map[string]any{
		"request": request, "confirmed": true, "username": session.User.Username})
	wantStatus(t, "agreeing to sign in on the phone", r, http.StatusOK)
	var next struct {
		Redirect string `json:"redirect"`
	}
	r.JSON(t, &next)
	back, query, _ := strings.Cut(next.Redirect, "?")
	q, err := url.ParseQuery(query)
	if err != nil || back != phoneReturn || q.Get("state") != state || q.Get("code") == "" {
		t.Fatalf("the Hub sends the User back to %q, want %s with a code", next.Redirect, phoneReturn)
	}

	r = p.http.PostForm(provider.Token, url.Values{"grant_type": {"authorization_code"}, "code": {q.Get("code")},
		"redirect_uri": {phoneReturn}, "client_id": {client}, "code_verifier": {verifier}})
	wantStatus(t, "trading the code for tokens", r, http.StatusOK)
	var tokens struct {
		AccessToken string `json:"access_token"`
		IDToken     string `json:"id_token"`
	}
	r.JSON(t, &tokens)
	p.accessToken = tokens.AccessToken

	// As the Sister App does, read the claim without checking the signature:
	// the token came straight from the token endpoint.
	parts := strings.Split(tokens.IDToken, ".")
	if len(parts) != 3 {
		t.Fatalf("the ID token has %d parts, want 3", len(parts))
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatal(err)
	}
	var claims struct {
		AppURL string `json:"app_url"`
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		t.Fatal(err)
	}
	p.appURL = claims.AppURL

	r = user.Get("/api/v1/me/devices")
	wantStatus(t, "listing phones", r, http.StatusOK)
	var list struct {
		Devices []struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		} `json:"devices"`
	}
	r.JSON(t, &list)
	if len(list.Devices) != 1 || list.Devices[0].Name != device {
		t.Fatalf("the User's phones are %+v, want %s", list.Devices, device)
	}
	p.deviceID = list.Devices[0].ID
	return p
}
