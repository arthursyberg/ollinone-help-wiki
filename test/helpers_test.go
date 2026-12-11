//go:build integration

package integration

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/arthursyberg/OllinOne/test/integration/harness"
)

const (
	appID         = "fyi.ollinone.helpwiki"
	helpURL       = "https://help." + harness.Domain
	movedDomain   = "ollinone-moved.example.org"
	movedHubURL   = "https://hub." + movedDomain
	movedHelpURL  = "https://help." + movedDomain
	tokenWindow   = 3 * time.Second
	tokenWaitTime = 4 * time.Second
	totpPeriod    = 30
)

var (
	imageOnce        sync.Once
	helpWikiImageRef string
	imageBuildErr    error
	registryName     string
	builtImageTag    string
)

func repoRoot() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Clean(filepath.Join(filepath.Dir(file), ".."))
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// helpWikiImage returns a digest-pinned image reference for the Help Wiki App.
// If HELPWIKI_IMAGE is set (for example by CI after pushing to a throwaway
// registry), it is used directly; otherwise a local registry:3 container is
// started and the App image is built and pushed to it once per test binary.
func helpWikiImage(t testing.TB) string {
	t.Helper()
	imageOnce.Do(func() {
		if ref := os.Getenv("HELPWIKI_IMAGE"); ref != "" {
			helpWikiImageRef = ref
			return
		}
		helpWikiImageRef, imageBuildErr = buildAndPushHelpWikiImage()
	})
	if imageBuildErr != nil {
		t.Fatalf("building Help Wiki image: %v", imageBuildErr)
	}
	return helpWikiImageRef
}

func buildAndPushHelpWikiImage() (string, error) {
	root := repoRoot()
	registryName = "helpwiki-it-registry-" + randomHex(6)
	if out, err := exec.Command("docker", "run", "--detach", "--name", registryName,
		"--publish", "127.0.0.1::5000", "registry:3").CombinedOutput(); err != nil {
		return "", fmt.Errorf("starting throwaway registry: %v\n%s", err, out)
	}

	var addr string
	for range 50 {
		out, err := exec.Command("docker", "port", registryName, "5000").Output()
		addr = strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
		if err == nil && addr != "" {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if addr == "" {
		return "", fmt.Errorf("throwaway registry published no port")
	}

	repo := addr + "/ollinone-help-wiki"
	builtImageTag = repo + ":" + randomHex(6)
	ldflags := "-X github.com/arthursyberg/ollinone-help-wiki/internal/server.sessionTokenWindowOverride=" + tokenWindow.String()
	cmd := exec.Command("docker", "build", "--quiet", "--build-arg", "GO_LDFLAGS="+ldflags, "--tag", builtImageTag, ".")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("docker build: %v\n%s", err, out)
	}

	var pushErr error
	for range 30 {
		if out, err := exec.Command("docker", "push", "--quiet", builtImageTag).CombinedOutput(); err == nil {
			pushErr = nil
			break
		} else {
			pushErr = fmt.Errorf("docker push: %v\n%s", err, out)
		}
		time.Sleep(300 * time.Millisecond)
	}
	if pushErr != nil {
		return "", pushErr
	}

	out, err := exec.Command("docker", "image", "inspect", "--format", "{{range .RepoDigests}}{{println .}}{{end}}", builtImageTag).Output()
	if err != nil {
		return "", fmt.Errorf("inspecting %s: %v", builtImageTag, err)
	}
	for _, d := range strings.Fields(string(out)) {
		if strings.HasPrefix(d, repo+"@sha256:") {
			return d, nil
		}
	}
	return "", fmt.Errorf("%s has no digest from registry: %q", builtImageTag, out)
}

func cleanupHelpWikiRegistry() {
	if builtImageTag != "" {
		_ = exec.Command("docker", "image", "rm", "--force", builtImageTag).Run()
	}
	if registryName != "" {
		_ = exec.Command("docker", "rm", "--force", "--volumes", registryName).Run()
	}
}

// customSource creates a temporary Git repository holding the Help Wiki App
// Package with its image digest filled in, and returns the .git path for
// harness.WithCommunitySource.
func customSource(t testing.TB, edit func(manifest string) string) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "helpwiki-source-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })

	if out, err := exec.Command("git", "init", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	source := filepath.Join(dir, ".git")
	publishToSource(t, source, edit)
	return source
}

// publishToSource replaces the Help Wiki package in source and commits a new
// revision so the Hub sees it after refreshing the Shop.
func publishToSource(t testing.TB, source string, edit func(manifest string) string) {
	t.Helper()
	dir := filepath.Dir(source)
	appDir := filepath.Join(dir, "apps", "helpwiki")
	if err := os.RemoveAll(appDir); err != nil {
		t.Fatal(err)
	}
	if err := copyDir(filepath.Join(repoRoot(), "package"), appDir); err != nil {
		t.Fatalf("copying package: %v", err)
	}

	manifestPath := filepath.Join(appDir, "ollinone.yaml")
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	manifest := strings.ReplaceAll(string(raw), "{{IMAGE}}", helpWikiImage(t))
	if edit != nil {
		manifest = edit(manifest)
	}
	if err := os.WriteFile(manifestPath, []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, args := range [][]string{
		{"-C", dir, "add", "-A"},
		// No background maintenance: its lock file comes and goes under the walk below.
		{"-C", dir, "-c", "maintenance.auto=false", "-c", "gc.auto=0", "-c", "user.name=Help Wiki Tests", "-c", "user.email=tests@ollinone.invalid", "commit", "--allow-empty", "-m", "Publish Help Wiki"},
	} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}

	if err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		mode := fs.FileMode(0o644)
		if d.IsDir() {
			mode = 0o755
		}
		return os.Chmod(path, mode)
	}); err != nil {
		t.Fatal(err)
	}
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0o644)
	})
}

type authenticator struct {
	secret []byte
	last   int64
}

func newAuthenticator(t *testing.T, secret string) *authenticator {
	t.Helper()
	b, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	if err != nil {
		t.Fatalf("decoding authenticator secret %q: %v", secret, err)
	}
	return &authenticator{secret: b}
}

func (a *authenticator) code() string {
	nowUnix := time.Now().Unix()
	now := nowUnix / totpPeriod
	oldest := now - 1
	if nowUnix%totpPeriod >= totpPeriod-5 {
		oldest = now
	}
	step := max(a.last+1, oldest)
	for step > now+1 {
		time.Sleep(time.Second)
		now = time.Now().Unix() / totpPeriod
	}
	a.last = step
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(step))
	mac := hmac.New(sha1.New, a.secret)
	mac.Write(msg[:])
	sum := mac.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	return fmt.Sprintf("%06d", (binary.BigEndian.Uint32(sum[off:])&0x7fffffff)%1_000_000)
}

type firstAdmin struct {
	client   *harness.Client
	password string
	auth     *authenticator
}

func setUpAdmin(t *testing.T, hub *harness.Hub, username string) *firstAdmin {
	t.Helper()
	const password = "a long admin password"
	c := hub.SetupClient(t)
	r := c.Post("/api/v1/setup", map[string]string{"username": username, "password": password})
	wantStatus(t, "start setup", r, http.StatusCreated)
	var started struct {
		SetupToken  string `json:"setupToken"`
		RecoveryKit struct {
			RecoveryCode string `json:"recoveryCode"`
		} `json:"recoveryKit"`
	}
	r.JSON(t, &started)
	r = c.Post("/api/v1/setup/complete", map[string]string{
		"setupToken":   started.SetupToken,
		"recoveryCode": started.RecoveryKit.RecoveryCode,
	})
	wantStatus(t, "complete setup", r, http.StatusOK)

	r = c.Post("/api/v1/me/second-factor", nil)
	wantStatus(t, "start second factor", r, http.StatusCreated)
	var sf struct {
		Secret string `json:"secret"`
	}
	r.JSON(t, &sf)
	auth := newAuthenticator(t, sf.Secret)
	wantStatus(t, "confirm second factor",
		c.Post("/api/v1/me/second-factor/confirm", map[string]string{"code": auth.code()}),
		http.StatusNoContent)

	return &firstAdmin{client: c, password: password, auth: auth}
}

func inviteUser(t *testing.T, hub *harness.Hub, admin *harness.Client, username, password string) *harness.Client {
	t.Helper()
	r := admin.Post("/api/v1/invites", nil)
	wantStatus(t, "create invite", r, http.StatusCreated)
	var l struct {
		Token string `json:"token"`
	}
	r.JSON(t, &l)
	c := hub.Client(t)
	wantStatus(t, "join as "+username,
		c.Post("/api/v1/join", map[string]string{"token": l.Token, "username": username, "password": password}),
		http.StatusCreated)
	return c
}

func installHelpWiki(t *testing.T, admin *harness.Client) {
	t.Helper()
	r := admin.WithTimeout(5*time.Minute).Post("/api/v1/apps", map[string]string{"appId": appID})
	wantStatus(t, "install Help Wiki", r, http.StatusCreated)
}

func follow(t *testing.T, c *harness.Client, rawURL string) (*harness.Response, *url.URL) {
	t.Helper()
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	for range 12 {
		r := c.DoURL(http.MethodGet, u.String(), nil)
		if r.StatusCode < 300 || r.StatusCode >= 400 {
			return r, u
		}
		next, err := u.Parse(r.Header.Get("Location"))
		if err != nil {
			t.Fatalf("redirect from %s to %q: %v", u, r.Header.Get("Location"), err)
		}
		u = next
	}
	t.Fatalf("too many redirects, last at %s", u)
	return nil, nil
}

func openHelpAt(t *testing.T, c *harness.Client, targetURL, hubDomain string) string {
	t.Helper()
	r, at := follow(t, c, targetURL)
	if r.StatusCode != http.StatusOK || at.Host != "hub."+hubDomain || at.Path != "/app-sign-in" {
		t.Fatalf("opening %s ended at %s with %s %s, want Hub /app-sign-in", targetURL, at, r.Status, r.Body)
	}
	req := at.Query().Get("request")
	if req == "" {
		t.Fatalf("missing sign-in request in %s", at)
	}
	return req
}

func continueToHelp(t *testing.T, c *harness.Client, request string) (*harness.Response, *url.URL) {
	t.Helper()
	r := c.Post("/api/v1/app-sign-in", map[string]string{"request": request})
	wantStatus(t, "continuing to Help Wiki", r, http.StatusOK)
	var next struct {
		Redirect string `json:"redirect"`
	}
	r.JSON(t, &next)
	return follow(t, c, next.Redirect)
}

func errorCode(t *testing.T, r *harness.Response) string {
	t.Helper()
	var body struct {
		Error json.RawMessage `json:"error"`
	}
	r.JSON(t, &body)
	var asObj struct {
		Code string `json:"code"`
	}
	if json.Unmarshal(body.Error, &asObj) == nil && asObj.Code != "" {
		return asObj.Code
	}
	var asStr string
	_ = json.Unmarshal(body.Error, &asStr)
	return asStr
}

func wantStatus(t *testing.T, what string, r *harness.Response, status int) {
	t.Helper()
	if r.StatusCode != status {
		t.Fatalf("%s: got %s %s, want %d", what, r.Status, r.Body, status)
	}
}

func wantError(t *testing.T, what string, r *harness.Response, status int, code string) {
	t.Helper()
	if r.StatusCode != status || errorCode(t, r) != code {
		t.Fatalf("%s: got %s %s, want %d %s", what, r.Status, r.Body, status, code)
	}
}

func eventually(t *testing.T, timeout time.Duration, what string, fn func() string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var reason string
	for {
		if reason = fn(); reason == "" {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s: %s", what, reason)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
