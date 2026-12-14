package cmd

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// cwdProbeTimeout bounds each subprocess the dead-cwd check starts, so the
// check can never become the hang the responsiveness probe exists to prevent.
// lsof in particular can block on a stale network mount.
const cwdProbeTimeout = 2 * time.Second

// boundedOutput runs a command with cwdProbeTimeout and returns its stdout.
func boundedOutput(name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), cwdProbeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.WaitDelay = 500 * time.Millisecond
	return cmd.Output()
}

// serverCwdDead reports whether the running tmux server's working directory
// has been deleted. tmux 3.7 ignores -c for new panes in that state, so every
// shell starts in the dead directory ("getcwd: cannot access parent
// directories"). Best-effort: any doubt returns false.
func serverCwdDead(tmuxBin string) (dead bool, pid int) {
	out, err := boundedOutput(tmuxBin, "display-message", "-p", "#{pid}")
	if err != nil {
		return false, 0
	}
	pid, err = strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil || pid <= 0 {
		return false, 0
	}
	if runtime.GOOS == "linux" {
		link, err := os.Readlink(fmt.Sprintf("/proc/%d/cwd", pid))
		return err == nil && procCwdDead(link), pid
	}
	// macOS: lsof reports the cwd's inode and a (possibly stale) name. The
	// directory is gone if the name doesn't exist or is now a different inode.
	out, err = boundedOutput("lsof", "-a", "-p", strconv.Itoa(pid), "-d", "cwd", "-Fin")
	if err != nil {
		return false, pid
	}
	return lsofCwdDead(string(out)), pid
}

// procCwdDead reports whether a /proc/<pid>/cwd link target marks a deleted
// directory. Linux appends " (deleted)" to it.
func procCwdDead(link string) bool {
	return strings.HasSuffix(link, " (deleted)")
}

// lsofCwdDead parses `lsof -Fin` output ("i<inode>" and "n<name>" lines).
func lsofCwdDead(out string) bool {
	var ino uint64
	var name string
	for _, l := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(l, "i"):
			ino, _ = strconv.ParseUint(l[1:], 10, 64)
		case strings.HasPrefix(l, "n"):
			name = l[1:]
		}
	}
	if name == "" || ino == 0 {
		return false
	}
	fi, err := os.Stat(name)
	if err != nil {
		// Only "no such file" is evidence of deletion. A permission error or
		// a transient failure says nothing, and a false alarm would send the
		// user off to restart a healthy server.
		return errors.Is(err, fs.ErrNotExist)
	}
	return statInode(fi) != ino
}

// warnDeadServerCwd tells the user when the tmux server's cwd is gone, rather
// than letting every new pane break silently. It only warns: repairing a live
// server means attaching a debugger to it, which is the user's call (the steps
// are in docs/troubleshooting.md).
func warnDeadServerCwd() {
	tmuxBin, err := exec.LookPath("tmux")
	if err != nil {
		return
	}
	dead, pid := serverCwdDead(tmuxBin)
	if !dead {
		return
	}
	fmt.Fprintf(os.Stderr, "noz: warning: the tmux server (pid %d) is running in a directory that was deleted, "+
		"so new panes and windows will fail with \"getcwd: cannot access parent directories\".\n"+
		"  Restart tmux ('tmux kill-server', then 'noz restore'), or see docs/troubleshooting.md "+
		"for a repair that keeps your sessions.\n", pid)
}
