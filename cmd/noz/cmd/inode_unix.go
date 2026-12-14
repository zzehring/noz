//go:build unix

package cmd

import (
	"os"
	"syscall"
)

func statInode(fi os.FileInfo) uint64 {
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		return uint64(st.Ino) //nolint:unconvert // width differs per OS
	}
	return 0
}
