package cmd

import (
	"os"
	"os/exec"
)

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

// inStableDir runs cmd from stableDir() instead of noz's own cwd, with extra
// appended to the environment (inherited from noz unless cmd.Env is already
// set). Use it for tmux commands that start the server or attach a client.
//
// The server keeps the cwd of whatever process started it, and tmux 3.7
// ignores -c for new panes once that directory is deleted, so every shell
// started from it fails with "getcwd: cannot access parent directories". A
// client's cwd is also what a user's own new-window or split binding without
// -c falls back to. Session and window start dirs are always passed with -c,
// so this does not change where work happens.
//
// Pass environment through extra, not by assigning cmd.Env afterwards, which
// would drop the PWD this sets.
func inStableDir(cmd *exec.Cmd, extra ...string) *exec.Cmd {
	d := stableDir()
	cmd.Dir = d
	env := cmd.Env
	if env == nil {
		env = os.Environ()
	}
	cmd.Env = append(append(env, extra...), "PWD="+d)
	return cmd
}
