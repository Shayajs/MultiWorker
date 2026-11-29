//go:build !windows

package main

import (
	"os"
	"path/filepath"
	"syscall"
)

var instanceLock *os.File

func lockInstance() bool {
	file, err := os.OpenFile(filepath.Join(os.TempDir(), "multiworker.lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return true
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		file.Close()
		return false
	}
	instanceLock = file
	return true
}
