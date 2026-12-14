//go:build !unix

package cmd

import "os"

// statInode is unavailable here; serverCwdDead never runs off unix, but the
// build must still succeed.
func statInode(os.FileInfo) uint64 { return 0 }
