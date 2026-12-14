package cmd

import (
	"os"
	"strconv"
	"testing"
)

func TestLsofCwdDead(t *testing.T) {
	dir := t.TempDir()
	fi, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	live := "p1\nfcwd\ni" + strconv.FormatUint(statInode(fi), 10) + "\nn" + dir + "\n"

	if lsofCwdDead(live) {
		t.Error("a path that exists with the same inode must not be dead")
	}
	if !lsofCwdDead("p1\nfcwd\ni1\nn" + dir + "\n") {
		t.Error("same name, different inode (dir was replaced) should be dead")
	}
	if !lsofCwdDead("p1\nfcwd\ni1\nn/definitely/not/here\n") {
		t.Error("missing path should be dead")
	}
	if lsofCwdDead("") {
		t.Error("empty output should not be dead")
	}
}

func TestProcCwdDead(t *testing.T) {
	if !procCwdDead("/home/u/work/x (deleted)") {
		t.Error("a deleted link should be dead")
	}
	if procCwdDead("/home/u/work/x") {
		t.Error("a normal link should not be dead")
	}
}

// A stat that fails for a reason other than "does not exist" is inconclusive,
// so it must not be reported as a deleted directory.
func TestLsofCwdDeadInconclusiveStat(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	parent := t.TempDir()
	child := parent + "/cwd"
	if err := os.Mkdir(child, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(parent, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(parent, 0o755) })
	if lsofCwdDead("p1\nfcwd\ni1\nn" + child + "\n") {
		t.Error("a permission error must not count as a deleted directory")
	}
}
