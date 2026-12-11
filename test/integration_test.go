//go:build integration

package integration

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/arthursyberg/OllinOne/test/integration/harness"
)

func TestAppInstallsFromCustomSourceAndPassesHealthCheck(t *testing.T) {
	t.Parallel()
	source := customSource(t, nil)
	hub := harness.Start(t, harness.WithCommunitySource(source))
	admin := setUpAdmin(t, hub, "ana").client

	r := admin.Get("/api/v1/shop")
	wantStatus(t, "listing Shop", r, http.StatusOK)
	var shopResp struct {
		Apps []struct {
			ID        string `json:"id"`
			Source    string `json:"source"`
			Installed bool   `json:"installed"`
		} `json:"apps"`
	}
	r.JSON(t, &shopResp)
	if len(shopResp.Apps) != 1 || shopResp.Apps[0].ID != appID ||
		shopResp.Apps[0].Source != "community" || shopResp.Apps[0].Installed {
		t.Fatalf("shop = %+v, want %s from community, not installed", shopResp.Apps, appID)
	}

	r = admin.WithTimeout(5*time.Minute).Post("/api/v1/apps", map[string]string{"appId": appID})
	wantStatus(t, "installing Help Wiki", r, http.StatusCreated)
	var installed struct {
		App struct {
			ID  string `json:"id"`
			URL string `json:"url"`
		} `json:"app"`
	}
	r.JSON(t, &installed)
	if installed.App.ID != appID || installed.App.URL != helpURL {
		t.Fatalf("installed = %+v, want id=%s url=%s", installed.App, appID, helpURL)
	}

	health := hub.Client(t).DoURL(http.MethodGet, helpURL+"/healthz", nil)
	wantStatus(t, "Help Wiki health check", health, http.StatusOK)
	if strings.TrimSpace(string(health.Body)) != "ok" {
		t.Fatalf("healthz body = %q, want ok", health.Body)
	}
}

func TestSignInFlowAndReturnToHandling(t *testing.T) {
	t.Parallel()
	source := customSource(t, nil)
	hub := harness.Start(t, harness.WithCommunitySource(source))
	admin := setUpAdmin(t, hub, "ana").client
	installHelpWiki(t, admin)
	const boPassword = "bo's long password"
	bo := inviteUser(t, hub, admin, "bo", boPassword)

	// Signed-in User opens a Help Page directly via Hub SSO and lands on it.
	req := openHelpAt(t, bo, helpURL+"/signing-in", harness.Domain)
	r, at := continueToHelp(t, bo, req)
	wantStatus(t, "signed-in User landing on Help Page", r, http.StatusOK)
	if at.String() != helpURL+"/signing-in" || !strings.Contains(string(r.Body), "Signing in") {
		t.Fatalf("landed at %s (%s), want %s/signing-in", at, r.Status, helpURL)
	}

	// Subsequent page opens directly with the App session cookie.
	direct := bo.DoURL(http.MethodGet, helpURL+"/the-recovery-kit", nil)
	wantStatus(t, "direct Help Page with session", direct, http.StatusOK)
	if !strings.Contains(string(direct.Body), "Recovery Kit") {
		t.Fatalf("unexpected body on /the-recovery-kit: %s", direct.Body)
	}

	// Signed-out User signs in at the Hub and lands on the requested Help Page.
	signedOut := hub.Client(t)
	req = openHelpAt(t, signedOut, helpURL+"/the-recovery-kit", harness.Domain)
	wantError(t, "continuing before Hub sign-in",
		signedOut.Post("/api/v1/app-sign-in", map[string]string{"request": req}),
		http.StatusUnauthorized, "not_signed_in")
	wantStatus(t, "signing in as bo",
		signedOut.Post("/api/v1/session", map[string]string{"username": "bo", "password": boPassword}),
		http.StatusOK)
	r, at = continueToHelp(t, signedOut, req)
	wantStatus(t, "signed-out User landing on requested Help Page", r, http.StatusOK)
	if at.String() != helpURL+"/the-recovery-kit" || !strings.Contains(string(r.Body), "Recovery Kit") {
		t.Fatalf("landed at %s, want %s/the-recovery-kit", at, helpURL)
	}

	// External return_to redirects are ignored and fall back to "/".
	for _, external := range []string{"https://evil.example/phish", "//evil.example/phish"} {
		freshBo := hub.Client(t)
		wantStatus(t, "signing in as bo",
			freshBo.Post("/api/v1/session", map[string]string{"username": "bo", "password": boPassword}),
			http.StatusOK)
		req = openHelpAt(t, freshBo, helpURL+"/login?return_to="+url.QueryEscape(external), harness.Domain)
		r, at = continueToHelp(t, freshBo, req)
		wantStatus(t, "external return_to fallback", r, http.StatusOK)
		if at.String() != helpURL+"/" {
			t.Fatalf("return_to=%q landed at %s, want %s/", external, at, helpURL)
		}
	}
}

func TestUnauthenticatedRequestsRefuseContent(t *testing.T) {
	t.Parallel()
	source := customSource(t, nil)
	hub := harness.Start(t, harness.WithCommunitySource(source))
	admin := setUpAdmin(t, hub, "ana").client
	installHelpWiki(t, admin)
	bo := inviteUser(t, hub, admin, "bo", "bo's long password")

	anon := hub.Client(t)
	for _, path := range []string{"/", "/signing-in", "/the-recovery-kit"} {
		r := anon.DoURL(http.MethodGet, helpURL+path, nil)
		if r.StatusCode != http.StatusFound || !strings.HasPrefix(r.Header.Get("Location"), "/login") {
			t.Fatalf("unauthenticated GET %s = %s (Location=%q), want 302 to /login", path, r.Status, r.Header.Get("Location"))
		}
		if strings.Contains(string(r.Body), "Signing in") || strings.Contains(string(r.Body), "Recovery Kit") {
			t.Fatalf("unauthenticated GET %s leaked content", path)
		}
	}

	r := anon.DoURL(http.MethodGet, helpURL+"/phone/pages", nil)
	wantStatus(t, "unauthenticated /phone/pages", r, http.StatusUnauthorized)

	r = anon.DoURLWithHeaders(http.MethodGet, helpURL+"/phone/pages", nil,
		http.Header{"Authorization": {"Bearer bogus-token"}})
	wantStatus(t, "invalid bearer on /phone/pages", r, http.StatusUnauthorized)

	// Paired Sister App fetches /phone/pages and loses access when disconnected.
	pairResp := bo.Post("/api/v1/apps/"+appID+"/pairing", nil)
	wantStatus(t, "create pairing code", pairResp, http.StatusCreated)
	var code struct {
		Code string `json:"code"`
		Hub  string `json:"hub"`
	}
	pairResp.JSON(t, &code)

	phone := hub.Client(t)
	paired := phone.DoURL(http.MethodPost, code.Hub+"/api/v1/pairing",
		map[string]string{"code": code.Code, "device": "Bo's phone"})
	wantStatus(t, "pair phone", paired, http.StatusOK)
	var p struct {
		DeviceID     int64  `json:"deviceId"`
		Issuer       string `json:"issuer"`
		ClientID     string `json:"clientId"`
		RefreshToken string `json:"refreshToken"`
	}
	paired.JSON(t, &p)

	tokResp := phone.PostForm(p.Issuer+"/oauth/token", url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {p.RefreshToken},
		"client_id":     {p.ClientID},
	})
	wantStatus(t, "phone token refresh", tokResp, http.StatusOK)
	var tokens struct {
		AccessToken string `json:"access_token"`
	}
	tokResp.JSON(t, &tokens)

	pagesResp := phone.DoURLWithHeaders(http.MethodGet, helpURL+"/phone/pages", nil,
		http.Header{"Authorization": {"Bearer " + tokens.AccessToken}})
	wantStatus(t, "paired phone /phone/pages", pagesResp, http.StatusOK)
	var pages struct {
		Pages []struct {
			Slug string `json:"slug"`
		} `json:"pages"`
	}
	pagesResp.JSON(t, &pages)
	if len(pages.Pages) == 0 {
		t.Fatal("/phone/pages returned 0 pages")
	}

	wantStatus(t, "disconnect phone", bo.Do(http.MethodDelete, "/api/v1/me/devices/"+itoa(p.DeviceID), nil), http.StatusNoContent)
	revoked := phone.DoURLWithHeaders(http.MethodGet, helpURL+"/phone/pages", nil,
		http.Header{"Authorization": {"Bearer " + tokens.AccessToken}})
	wantStatus(t, "disconnected phone /phone/pages", revoked, http.StatusUnauthorized)
}

func TestRestrictionsBlockSignInAndRevokeAccess(t *testing.T) {
	t.Parallel()
	source := customSource(t, nil)
	hub := harness.Start(t, harness.WithCommunitySource(source))
	admin := setUpAdmin(t, hub, "ana").client
	installHelpWiki(t, admin)
	const boPassword = "bo's long password"
	bo := inviteUser(t, hub, admin, "bo", boPassword)

	// bo signs in before being restricted.
	req := openHelpAt(t, bo, helpURL+"/signing-in", harness.Domain)
	r, _ := continueToHelp(t, bo, req)
	wantStatus(t, "bo opens Help Wiki before restriction", r, http.StatusOK)

	// Admin restricts Help Wiki to ana only.
	wantStatus(t, "restrict Help Wiki",
		admin.Do(http.MethodPut, "/api/v1/apps/"+appID+"/restriction", map[string]any{
			"restricted": true,
			"users":      []string{"ana"},
		}),
		http.StatusOK)

	// A new sign-in attempt by bo is blocked at the Hub.
	boFresh := hub.Client(t)
	wantStatus(t, "bo Hub sign-in",
		boFresh.Post("/api/v1/session", map[string]string{"username": "bo", "password": boPassword}),
		http.StatusOK)
	req = openHelpAt(t, boFresh, helpURL+"/signing-in", harness.Domain)
	wantError(t, "restricted bo signing into Help Wiki",
		boFresh.Post("/api/v1/app-sign-in", map[string]string{"request": req}),
		http.StatusForbidden, "app_not_allowed")

	// Already signed-in bo loses access once the token renewal window elapses.
	time.Sleep(tokenWaitTime)
	req = openHelpAt(t, bo, helpURL+"/signing-in", harness.Domain)
	wantError(t, "already signed-in bo after token window",
		bo.Post("/api/v1/app-sign-in", map[string]string{"request": req}),
		http.StatusForbidden, "app_not_allowed")

	// Lifting the restriction restores access.
	wantStatus(t, "lift restriction",
		admin.Do(http.MethodPut, "/api/v1/apps/"+appID+"/restriction", map[string]any{
			"restricted": false,
			"users":      []string{"ana"},
		}),
		http.StatusOK)
	req = openHelpAt(t, bo, helpURL+"/signing-in", harness.Domain)
	r, _ = continueToHelp(t, bo, req)
	wantStatus(t, "bo opens Help Wiki after restriction lifted", r, http.StatusOK)
}

func TestUserDeletionNoticeConfirmedAndBadNoticesRejected(t *testing.T) {
	t.Parallel()
	source := customSource(t, nil)
	hub := harness.Start(t,
		harness.WithCommunitySource(source),
		harness.WithEnv("OLLINONE_USER_DELETION_GRACE", "2s"),
		harness.WithEnv("OLLINONE_CHECK_INTERVAL", "1s"),
		harness.WithEnv("OLLINONE_NOTICE_RETRY_MIN", "1s"),
	)
	admin := setUpAdmin(t, hub, "ana").client
	installHelpWiki(t, admin)
	bo := inviteUser(t, hub, admin, "bo", "bo's long password")

	req := openHelpAt(t, bo, helpURL+"/signing-in", harness.Domain)
	r, _ := continueToHelp(t, bo, req)
	wantStatus(t, "bo opens Help Wiki", r, http.StatusOK)

	// Unsigned and bad-signature notices are rejected with 401.
	noticeBody := map[string]any{
		"id":      "user.deleted/fake",
		"type":    "user.deleted",
		"app":     appID,
		"subject": "fake-sub",
	}
	wantStatus(t, "unsigned notice",
		admin.DoURL(http.MethodPost, helpURL+"/ollinone/notices", noticeBody),
		http.StatusUnauthorized)
	wantStatus(t, "bad-signature notice",
		admin.DoURLWithHeaders(http.MethodPost, helpURL+"/ollinone/notices", noticeBody,
			http.Header{"OllinOne-Signature": {"invalid-signature"}}),
		http.StatusUnauthorized)

	// Deleting bo causes the Hub to deliver the notice and mark Help Wiki confirmed.
	del := admin.Do(http.MethodDelete, "/api/v1/users/bo", nil)
	wantStatus(t, "delete bo", del, http.StatusAccepted)
	var d struct {
		ID string `json:"id"`
	}
	del.JSON(t, &d)

	eventually(t, time.Minute, "Help Wiki confirming User Deletion", func() string {
		list := admin.Get("/api/v1/user-deletions")
		wantStatus(t, "list user deletions", list, http.StatusOK)
		var out struct {
			Deletions []struct {
				ID       string `json:"id"`
				Complete bool   `json:"complete"`
				Apps     []struct {
					ID          string     `json:"id"`
					ConfirmedAt *time.Time `json:"confirmedAt"`
				} `json:"apps"`
			} `json:"deletions"`
		}
		list.JSON(t, &out)
		for _, item := range out.Deletions {
			if item.ID != d.ID {
				continue
			}
			for _, a := range item.Apps {
				if a.ID == appID && a.ConfirmedAt != nil && item.Complete {
					return ""
				}
			}
			return "Help Wiki not confirmed yet"
		}
		return "deletion not found"
	})
}

func TestTokenRenewalKeepsUserSignedInAndLogoutSignsOut(t *testing.T) {
	t.Parallel()
	source := customSource(t, nil)
	hub := harness.Start(t, harness.WithCommunitySource(source))
	admin := setUpAdmin(t, hub, "ana").client
	installHelpWiki(t, admin)
	bo := inviteUser(t, hub, admin, "bo", "bo's long password")

	req := openHelpAt(t, bo, helpURL+"/signing-in", harness.Domain)
	r, _ := continueToHelp(t, bo, req)
	wantStatus(t, "bo opens Help Wiki", r, http.StatusOK)

	helpParsed, _ := url.Parse(helpURL)
	preLogoutCookies := bo.Cookies()
	_ = helpParsed

	// Wait past the token window so requireSession exercises refresh_token renewal.
	time.Sleep(tokenWaitTime)
	renewed := bo.DoURL(http.MethodGet, helpURL+"/the-recovery-kit", nil)
	wantStatus(t, "Help Page after token renewal", renewed, http.StatusOK)
	if !strings.Contains(string(renewed.Body), "Recovery Kit") {
		t.Fatalf("unexpected body after token renewal: %s", renewed.Body)
	}

	// Wait past the token window again and capture a cookie before POST /logout.
	time.Sleep(tokenWaitTime)
	stillIn := bo.DoURL(http.MethodGet, helpURL+"/signing-in", nil)
	wantStatus(t, "second renewal", stillIn, http.StatusOK)
	preLogoutCookies = stillIn.Cookies()

	// POST /logout revokes the refresh token and clears the session cookie.
	logout := bo.DoURL(http.MethodPost, helpURL+"/logout", nil)
	wantStatus(t, "POST /logout", logout, http.StatusOK)

	afterLogout := bo.DoURL(http.MethodGet, helpURL+"/", nil)
	if afterLogout.StatusCode != http.StatusFound || !strings.HasPrefix(afterLogout.Header.Get("Location"), "/login") {
		t.Fatalf("GET / after logout = %s (Location=%q), want 302 to /login",
			afterLogout.Status, afterLogout.Header.Get("Location"))
	}

	// Replaying the pre-logout cookie after its window expires fails because the
	// refresh token was revoked at the Hub.
	if len(preLogoutCookies) > 0 {
		time.Sleep(tokenWaitTime)
		replay := hub.ClientAt(t, helpURL)
		replay.SetCookies(preLogoutCookies)
		replayed := replay.DoURL(http.MethodGet, helpURL+"/", nil)
		if replayed.StatusCode != http.StatusFound || !strings.HasPrefix(replayed.Header.Get("Location"), "/login") {
			t.Fatalf("replayed cookie after logout = %s, want 302 to /login", replayed.Status)
		}
	}
}

func TestDomainMoveUninstallReinstallAndUpgrade(t *testing.T) {
	t.Parallel()
	source := customSource(t, nil)
	hub := harness.Start(t, harness.WithCommunitySource(source))
	ana := setUpAdmin(t, hub, "ana")
	admin := ana.client
	installHelpWiki(t, admin)
	const boPassword = "bo's long password"
	bo := inviteUser(t, hub, admin, "bo", boPassword)

	// Verify Help Wiki works before domain move.
	req := openHelpAt(t, bo, helpURL+"/signing-in", harness.Domain)
	r, _ := continueToHelp(t, bo, req)
	wantStatus(t, "bo opens Help Wiki before move", r, http.StatusOK)

	// Move Hub to a new domain.
	wantStatus(t, "start domain move",
		admin.Post("/api/v1/tunnel/change", map[string]string{"domain": movedDomain}),
		http.StatusAccepted)
	var verifyURL string
	eventually(t, time.Minute, "domain move waiting for verification", func() string {
		st := admin.Get("/api/v1/tunnel/change")
		wantStatus(t, "poll tunnel change", st, http.StatusOK)
		var c struct {
			State string `json:"state"`
			URL   string `json:"url"`
		}
		st.JSON(t, &c)
		if c.State == "verifying" {
			verifyURL = c.URL
			return ""
		}
		return "state=" + c.State
	})
	u, err := url.Parse(verifyURL)
	if err != nil {
		t.Fatal(err)
	}
	wantStatus(t, "verify domain move",
		hub.ClientAt(t, movedHubURL).WithTimeout(5*time.Minute).DoURL(
			http.MethodPost, movedHubURL+"/api/v1/tunnel/change/verify",
			map[string]string{"token": u.Query().Get("token")}),
		http.StatusOK)
	hub.MovedTo(movedDomain)

	wantStatus(t, "old domain healthz gone", hub.Client(t).DoURL(http.MethodGet, helpURL+"/healthz", nil), http.StatusNotFound)
	wantStatus(t, "new domain healthz", hub.ClientAt(t, movedHubURL).DoURL(http.MethodGet, movedHelpURL+"/healthz", nil), http.StatusOK)

	boMoved := hub.ClientAt(t, movedHubURL)
	wantStatus(t, "bo signs in at moved Hub",
		boMoved.Post("/api/v1/session", map[string]string{"username": "bo", "password": boPassword}),
		http.StatusOK)
	req = openHelpAt(t, boMoved, movedHelpURL+"/signing-in", movedDomain)
	r, _ = continueToHelp(t, boMoved, req)
	wantStatus(t, "bo opens Help Wiki at moved domain", r, http.StatusOK)

	// Admin signs in at moved Hub, uninstalls and reinstalls Help Wiki.
	adminMoved := hub.ClientAt(t, movedHubURL)
	wantStatus(t, "admin signs in at moved Hub",
		adminMoved.Post("/api/v1/session", map[string]string{
			"username": "ana",
			"password": ana.password,
			"code":     ana.auth.code(),
		}),
		http.StatusOK)
	wantStatus(t, "uninstall Help Wiki",
		adminMoved.WithTimeout(2*time.Minute).Do(http.MethodDelete, "/api/v1/apps/"+appID, nil),
		http.StatusNoContent)
	wantStatus(t, "healthz after uninstall",
		hub.ClientAt(t, movedHubURL).DoURL(http.MethodGet, movedHelpURL+"/healthz", nil),
		http.StatusNotFound)

	installHelpWiki(t, adminMoved)
	wantStatus(t, "healthz after reinstall",
		hub.ClientAt(t, movedHubURL).DoURL(http.MethodGet, movedHelpURL+"/healthz", nil),
		http.StatusOK)

	// Publish version 1.0.1 to custom Source and upgrade from 1.0.0.
	publishToSource(t, source, func(m string) string {
		m = strings.Replace(m, "version: 1.0.0", "version: 1.0.1", 1)
		return strings.Replace(m, "dataVersion: 1", "dataVersion: 1\nchanges: Updated help pages.", 1)
	})
	wantStatus(t, "refresh Shop", adminMoved.Post("/api/v1/shop/refresh", nil), http.StatusOK)

	updatesResp := adminMoved.Get("/api/v1/apps/updates")
	wantStatus(t, "list updates", updatesResp, http.StatusOK)
	var updates struct {
		Updates []struct {
			AppID   string `json:"appId"`
			From    string `json:"from"`
			Version string `json:"version"`
		} `json:"updates"`
	}
	updatesResp.JSON(t, &updates)
	if len(updates.Updates) != 1 || updates.Updates[0].AppID != appID ||
		updates.Updates[0].From != "1.0.0" || updates.Updates[0].Version != "1.0.1" {
		t.Fatalf("updates = %+v, want %s 1.0.0 -> 1.0.1", updates.Updates, appID)
	}

	wantStatus(t, "upgrade Help Wiki to 1.0.1",
		adminMoved.WithTimeout(5*time.Minute).Post("/api/v1/apps/"+appID+"/update", map[string]string{"version": "1.0.1"}),
		http.StatusOK)
	wantStatus(t, "healthz after upgrade",
		hub.ClientAt(t, movedHubURL).DoURL(http.MethodGet, movedHelpURL+"/healthz", nil),
		http.StatusOK)

	req = openHelpAt(t, boMoved, movedHelpURL+"/the-recovery-kit", movedDomain)
	r, _ = continueToHelp(t, boMoved, req)
	wantStatus(t, "bo opens Help Wiki after upgrade", r, http.StatusOK)
}
