package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
)

// serverCwdDead reports whether the running tmux server's working directory
// has been deleted. tmux 3.7 ignores -c for new panes in that state, so every
// shell starts in the dead directory ("getcwd: cannot access parent
// directories"). Best-effort: any doubt returns false.
func serverCwdDead() (dead bool, pid int) {
	out, err := exec.Command("tmux", "display-message", "-p", "#{pid}").Output()
	if err != nil {
		return false, 0
	}
	pid, err = strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil || pid <= 0 {
		return false, 0
	}
	if runtime.GOOS == "linux" {
		link, err := os.Readlink(fmt.Sprintf("/proc/%d/cwd", pid))
		return err == nil && strings.HasSuffix(link, " (deleted)"), pid
	}
	// macOS: lsof reports the cwd's inode and a (possibly stale) name. The
	// directory is gone if the name doesn't exist or is now a different inode.
	out, err = exec.Command("lsof", "-a", "-p", strconv.Itoa(pid), "-d", "cwd", "-Fin").Output()
	if err != nil {
		return false, pid
	}
	return lsofCwdDead(string(out)), pid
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
		return true
	}
	return statInode(fi) != ino
}

// warnDeadServerCwd tells the user when the tmux server's cwd is gone, with
// the fix, rather than letting every new pane break silently.
func warnDeadServerCwd() {
	dead, pid := serverCwdDead()
	if !dead {
		return
	}
	fmt.Fprintf(os.Stderr, "noz: warning: the tmux server (pid %d) is running in a deleted directory;\n"+
		"  new panes/windows will fail with \"getcwd: cannot access parent directories\".\n"+
		"  Fix without losing sessions: lldb --batch -p %d -o 'expr (int)chdir(\"'$HOME'\")' -o detach\n"+
		"  (Linux: gdb -p %d -batch -ex 'call (int)chdir(\"'$HOME'\")'). See docs/troubleshooting.md\n", pid, pid, pid)
}
