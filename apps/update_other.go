//go:build !windows

package main

import (
	"fmt"
	"os/exec"
)

func hideWindow(*exec.Cmd) {}

func launchUpdater(string) error {
	return fmt.Errorf("mise a jour disponible sur Windows")
}

func applyUpdate(string, string, string) {}
