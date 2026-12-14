package cmd

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// A tmux server keeps the cwd of whatever started it, so noz must not hand it
// a worktree directory (which may be removed later). The pinned PWD has to be
// the last entry of the final environment, including for callers that add
// their own variables.
func TestInStableDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PWD", "/some/worktree")

	c := inStableDir(exec.Command("tmux", "new"), "NOZ_SLUG=a", "NOZ_REPO=r")
	if c.Dir != home {
		t.Fatalf("Dir = %q, want %q", c.Dir, home)
	}
	env := map[string]string{}
	for _, kv := range c.Env {
		for i := 0; i < len(kv); i++ {
			if kv[i] == '=' {
				env[kv[:i]] = kv[i+1:] // last one wins, as in os/exec
				break
			}
		}
	}
	if env["PWD"] != home {
		t.Errorf("PWD = %q, want %q", env["PWD"], home)
	}
	if env["NOZ_SLUG"] != "a" || env["NOZ_REPO"] != "r" {
		t.Errorf("extra env lost: %v", env)
	}
	if last := c.Env[len(c.Env)-1]; last != "PWD="+home {
		t.Errorf("PWD must be last so it wins, got %q", last)
	}
}

// With no extra env and a preset cmd.Env, the preset is kept.
func TestInStableDirKeepsPresetEnv(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	c := exec.Command("tmux", "attach")
	c.Env = []string{"A=1"}
	inStableDir(c)
	if len(c.Env) != 2 || c.Env[0] != "A=1" || c.Env[1] != "PWD="+home {
		t.Fatalf("env = %v", c.Env)
	}
}

func TestStableDirFallback(t *testing.T) {
	t.Setenv("HOME", t.TempDir()+"/missing")
	if got := stableDir(); got != "/" {
		t.Fatalf("stableDir = %q, want /", got)
	}
}

func TestNozRootIsAbsolute(t *testing.T) {
	t.Setenv("NOZ_ROOT", "worktrees")
	got := nozRoot()
	if !filepath.IsAbs(got) {
		t.Fatalf("nozRoot() = %q, want an absolute path", got)
	}
	if filepath.Base(got) != "worktrees" {
		t.Errorf("nozRoot() = %q, want it to end in worktrees", got)
	}
}
