package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"
)

// tmuxResponsiveTimeout bounds how long noz waits for tmux to answer a trivial
// query before concluding the server is wedged. A healthy tmux replies in
// milliseconds; a local build with many sessions is still well under this.
const tmuxResponsiveTimeout = 5 * time.Second

// errTmuxUnresponsive means tmux was reachable but never answered. Treating
// that as "no such session" would be wrong (noz would try to create a
// duplicate), so callers surface it instead.
var errTmuxUnresponsive = errors.New("tmux is not responding")

// tmuxResponsive returns errTmuxUnresponsive (wrapped with a hint) if tmux does not
// answer within tmuxResponsiveTimeout. A missing server or tmux binary is not a
// hang and returns nil: the caller's normal path handles those.
func tmuxResponsive() error {
	bin, err := exec.LookPath("tmux")
	if err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), tmuxResponsiveTimeout)
	defer cancel()
	// Output, not Run: a hung tmux can leave child processes holding the
	// pipes; WaitDelay makes sure we still return promptly after the kill.
	cmd := exec.CommandContext(ctx, bin, "display-message", "-p", "ok")
	cmd.WaitDelay = time.Second
	_ = cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return fmt.Errorf("%w (no answer in %s)\n"+
			"  the tmux server looks wedged. Common cause: a plugin hook (tmux-resurrect/\n"+
			"  tmux-continuum save.sh) stacking up. Check `ps -axo command | grep -c save.sh`;\n"+
			"  kill those, or close the terminal window and retry. See docs/troubleshooting.md",
			errTmuxUnresponsive, tmuxResponsiveTimeout)
	}
	return nil
}

// stableDir is a directory that will outlive any worktree: $HOME, or "/" if
// that's unusable.
func stableDir() string {
	if h, err := os.UserHomeDir(); err == nil {
		if fi, err := os.Stat(h); err == nil && fi.IsDir() {
			return h
		}
	}
	return "/"
}

// inStableDir runs cmd from stableDir() instead of noz's own cwd. Use it for
// tmux commands that start the server or attach a client. The server keeps the
// cwd of whatever process started it, and a client's cwd is the default for
// any window made without -c. If that cwd is a worktree that later gets
// removed, every shell started from it dies with "getcwd: cannot access parent
// directories". Session and window start dirs are always passed with -c, so
// this changes nothing about where work happens.
func inStableDir(cmd *exec.Cmd) *exec.Cmd {
	d := stableDir()
	cmd.Dir = d
	if cmd.Env == nil {
		cmd.Env = os.Environ()
	}
	cmd.Env = append(cmd.Env, "PWD="+d)
	return cmd
}
