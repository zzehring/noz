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
