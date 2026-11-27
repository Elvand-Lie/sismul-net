package main

import (
	"os"
	"syscall"
)

// lockState serializes helper runs: two SSH requests never interleave state edits.
func lockState(path string) (func(), error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, errNode
	}
	if syscall.Flock(int(file.Fd()), syscall.LOCK_EX) != nil {
		file.Close()
		return nil, errNode
	}
	return func() { file.Close() }, nil
}
