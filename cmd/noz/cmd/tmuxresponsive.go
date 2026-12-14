package cmd

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"
)

// tmuxResponsiveTimeout bounds how long noz waits for tmux to answer a trivial
// query before concluding the server is wedged. A healthy tmux replies in
// milliseconds. It is a var so tests can lower it.
var tmuxResponsiveTimeout = 5 * time.Second

// errTmuxUnresponsive means tmux was reachable but never answered. Treating
// that as "no such session" would be wrong (noz would try to create a
// duplicate), so callers surface it instead.
var errTmuxUnresponsive = errors.New("tmux is not responding")

// tmuxResponsive returns errTmuxUnresponsive if tmux does not answer within
// tmuxResponsiveTimeout. A missing server or tmux binary is not a hang and
// returns nil: the caller's normal path handles those.
//
// Call it before acting on what tmux says (has-session, list-sessions, ...),
// so a hang stops the command with an explanation instead of blocking it.
func tmuxResponsive() error {
	bin, err := exec.LookPath("tmux")
	if err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), tmuxResponsiveTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "display-message", "-p", "ok")
	// A hung tmux can leave child processes holding its pipes; WaitDelay makes
	// Run return promptly after the kill.
	cmd.WaitDelay = time.Second
	// Only a failed run that also ran out the clock is a hang. A run that
	// finished successfully as the deadline fired is not.
	if err := cmd.Run(); err != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("%w (no answer in %s). A stuck tmux plugin script is a common cause, "+
			"such as tmux-resurrect or tmux-continuum saving. See docs/troubleshooting.md",
			errTmuxUnresponsive, tmuxResponsiveTimeout)
	}
	return nil
}
