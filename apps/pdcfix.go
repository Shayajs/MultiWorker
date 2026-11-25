package main

import (
	_ "embed"
	"os"
	"path/filepath"
)

//go:embed pdcfix/pdcfix.jar
var pdcFixJar []byte

func pdcAgent(dir string) string {
	path := filepath.Join(dir, "pdcfix.jar")
	if err := os.WriteFile(path, pdcFixJar, 0o644); err != nil {
		return ""
	}
	return path
}
