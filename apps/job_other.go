//go:build !windows

package main

import "os"

func holdChildren(*App, *os.Process) {}

func releaseChildren(*App) {}

func reapBedrock(string) {}
