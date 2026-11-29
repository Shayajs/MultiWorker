//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

func showWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000008 | 0x00000200}
}

func endJava(dir string) {
	if dir == "" {
		return
	}
	needle := strings.ReplaceAll(filepath.Join(dir, "runtime"), `'`, `''`)
	cmd := exec.Command("powershell.exe", "-NoProfile", "-Command",
		`$n='`+needle+`'; Get-CimInstance Win32_Process -Filter "Name='java.exe'" | Where-Object { $_.CommandLine -like ('*'+$n+'*') } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }`)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
	_ = cmd.Run()
}

func waitPid(pid uint32) {
	if pid == 0 {
		time.Sleep(time.Second)
		return
	}
	handle, err := windows.OpenProcess(windows.SYNCHRONIZE, false, pid)
	if err != nil {
		time.Sleep(2 * time.Second)
		return
	}
	defer windows.CloseHandle(handle)
	windows.WaitForSingleObject(handle, 30000)
}

func relaunchElevated() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	args := append([]string{}, os.Args[1:]...)
	args = append(args, "--elevated")
	quoted := make([]string, len(args))
	for i, arg := range args {
		quoted[i] = `"` + strings.ReplaceAll(arg, `"`, `\"`) + `"`
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	file, _ := windows.UTF16PtrFromString(exe)
	line, _ := windows.UTF16PtrFromString(strings.Join(quoted, " "))
	return windows.ShellExecute(0, verb, file, line, nil, windows.SW_SHOWNORMAL)
}
