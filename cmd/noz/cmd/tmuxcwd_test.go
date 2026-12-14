package cmd

import "testing"

func TestLsofCwdDead(t *testing.T) {
	if lsofCwdDead("p1\nfcwd\ni1\nn/definitely/not/here\n") != true {
		t.Fatal("missing path should be dead")
	}
	if lsofCwdDead("") {
		t.Fatal("empty output should not be dead")
	}
	dir := t.TempDir()
	if !lsofCwdDead("p1\nfcwd\ni1\nn" + dir + "\n") {
		t.Fatal("inode mismatch should be dead")
	}
}
