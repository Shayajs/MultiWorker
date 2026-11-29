//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
)

func showWindow(*exec.Cmd) {}

func endJava(string) {}

func waitPid(uint32) {}

func relaunchElevated() error {
	return fmt.Errorf("elevation windows")
}

func osExecutable() (string, error) {
	return os.Executable()
}
