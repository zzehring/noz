package cmd

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// A tmux that never answers must produce errTmuxUnresponsive, not a hang.
func TestTmuxResponsiveHang(t *testing.T) {
	dir := t.TempDir()
	fake := filepath.Join(dir, "tmux")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\nsleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	start := time.Now()
	err := tmuxResponsive()
	if !errors.Is(err, errTmuxUnresponsive) {
		t.Fatalf("want errTmuxUnresponsive, got %v", err)
	}
	if d := time.Since(start); d > tmuxResponsiveTimeout+3*time.Second {
		t.Fatalf("probe took %s, expected about %s", d, tmuxResponsiveTimeout)
	}
}

// A tmux that answers (even with an error, like "no server") is not a hang.
func TestTmuxResponsiveFastFailIsNotHang(t *testing.T) {
	dir := t.TempDir()
	fake := filepath.Join(dir, "tmux")
	if err := os.WriteFile(fake, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	if err := tmuxResponsive(); err != nil {
		t.Fatalf("want nil, got %v", err)
	}
}

// A tmux server keeps the cwd of whatever started it, so noz must not hand it
// a worktree directory (which may be removed later).
func TestInStableDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	c := exec.Command("tmux", "attach")
	c.Env = []string{"A=1", "PWD=/some/worktree"}
	inStableDir(c)
	if c.Dir != home {
		t.Fatalf("Dir = %q, want %q", c.Dir, home)
	}
	last := c.Env[len(c.Env)-1]
	if last != "PWD="+home {
		t.Fatalf("PWD not pinned, env tail = %q", last)
	}
}

func TestStableDirFallback(t *testing.T) {
	t.Setenv("HOME", filepath.Join(t.TempDir(), "missing"))
	if got := stableDir(); got != "/" {
		t.Fatalf("stableDir = %q, want /", got)
	}
}
