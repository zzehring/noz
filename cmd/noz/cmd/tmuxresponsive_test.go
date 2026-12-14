package cmd

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeTmux puts a stub `tmux` first on PATH.
func fakeTmux(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tmux"), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// A tmux that never answers must produce errTmuxUnresponsive, not a hang.
func TestTmuxResponsiveHang(t *testing.T) {
	old := tmuxResponsiveTimeout
	tmuxResponsiveTimeout = 300 * time.Millisecond
	t.Cleanup(func() { tmuxResponsiveTimeout = old })
	fakeTmux(t, "exec sleep 30")

	start := time.Now()
	err := tmuxResponsive()
	if !errors.Is(err, errTmuxUnresponsive) {
		t.Fatalf("want errTmuxUnresponsive, got %v", err)
	}
	if !strings.Contains(err.Error(), "troubleshooting.md") {
		t.Errorf("error should point at the docs: %v", err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("probe took %s, expected about %s", d, tmuxResponsiveTimeout)
	}
}

// A hung tmux whose child keeps the output pipe open must not block Run past
// the timeout (the WaitDelay case).
func TestTmuxResponsiveHeldPipe(t *testing.T) {
	old := tmuxResponsiveTimeout
	tmuxResponsiveTimeout = 300 * time.Millisecond
	t.Cleanup(func() { tmuxResponsiveTimeout = old })
	fakeTmux(t, "sleep 30 &\nexec sleep 30")

	start := time.Now()
	if err := tmuxResponsive(); !errors.Is(err, errTmuxUnresponsive) {
		t.Fatalf("want errTmuxUnresponsive, got %v", err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("probe took %s with a held pipe", d)
	}
}

// A tmux that answers (even with an error, like "no server") is not a hang.
func TestTmuxResponsiveFastFailIsNotHang(t *testing.T) {
	fakeTmux(t, "exit 1")
	if err := tmuxResponsive(); err != nil {
		t.Fatalf("want nil, got %v", err)
	}
}
