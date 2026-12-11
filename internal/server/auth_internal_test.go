package server

import (
	"testing"
	"time"
)

func TestResolveSessionTokenWindow(t *testing.T) {
	orig := sessionTokenWindowOverride
	t.Cleanup(func() { sessionTokenWindowOverride = orig })

	sessionTokenWindowOverride = ""
	if got := resolveSessionTokenWindow(); got != defaultSessionTokenWindow {
		t.Fatalf("empty override = %v, want %v", got, defaultSessionTokenWindow)
	}

	sessionTokenWindowOverride = "3s"
	if got := resolveSessionTokenWindow(); got != 3*time.Second {
		t.Fatalf("3s override = %v, want 3s", got)
	}

	for _, invalid := range []string{"not-a-duration", "0s", "-5s"} {
		sessionTokenWindowOverride = invalid
		if got := resolveSessionTokenWindow(); got != defaultSessionTokenWindow {
			t.Fatalf("invalid override %q = %v, want %v", invalid, got, defaultSessionTokenWindow)
		}
	}
}
