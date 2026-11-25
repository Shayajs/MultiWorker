//go:build windows

package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
}

func launchUpdater(dir string) error {
	current, err := os.Executable()
	if err != nil {
		return err
	}
	name := filepath.Base(current)
	old := filepath.Join(dir, "MWOld.exe")
	next := filepath.Join(dir, "MWUpdate.exe")
	scriptPath := filepath.Join(dir, "MWUpdate.cmd")
	dest := filepath.Join(dir, name)
	body := "@echo off\r\n" +
		fmt.Sprintf("cd /d \"%s\"\r\n", dir) +
		fmt.Sprintf("if exist \"%s\" del /f /q \"%s\"\r\n", old, old) +
		"set n=0\r\n" +
		":waitold\r\n" +
		"set /a n+=1\r\n" +
		"if %n% GTR 90 exit /b 1\r\n" +
		fmt.Sprintf("move /Y \"%s\" \"%s\" >nul 2>&1\r\n", current, old) +
		"if errorlevel 1 (\r\n" +
		"  ping -n 2 127.0.0.1 >nul\r\n" +
		"  goto waitold\r\n" +
		")\r\n" +
		"set n=0\r\n" +
		":waitnew\r\n" +
		"set /a n+=1\r\n" +
		"if %n% GTR 90 (\r\n" +
		fmt.Sprintf("  move /Y \"%s\" \"%s\" >nul 2>&1\r\n", old, dest) +
		"  exit /b 1\r\n" +
		")\r\n" +
		fmt.Sprintf("move /Y \"%s\" \"%s\" >nul 2>&1\r\n", next, dest) +
		"if errorlevel 1 (\r\n" +
		"  ping -n 2 127.0.0.1 >nul\r\n" +
		"  goto waitnew\r\n" +
		")\r\n" +
		fmt.Sprintf("start \"\" \"%s\"\r\n", dest) +
		"del /f /q \"%~f0\"\r\n"
	if err := os.WriteFile(scriptPath, []byte(body), 0o644); err != nil {
		return err
	}
	cmd := exec.Command("cmd.exe", "/c", scriptPath)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: 0x00000008 | 0x00000200 | 0x08000000,
	}
	return cmd.Start()
}

func applyUpdate(pidText, src, dst string) {
	logPath := filepath.Join(filepath.Dir(dst), "update.log")
	logFile, _ := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	write := func(format string, args ...any) {
		if logFile != nil {
			fmt.Fprintf(logFile, format+"\n", args...)
		}
	}
	pid, _ := strconv.Atoi(pidText)
	write("attente %d", pid)
	waitPid(uint32(pid))
	var err error
	for i := 0; i < 40; i++ {
		err = replaceFile(src, dst)
		if err == nil {
			write("copie ok")
			break
		}
		write("copie: %v", err)
		time.Sleep(250 * time.Millisecond)
	}
	if err != nil {
		write("echec")
		return
	}
	cmd := exec.Command(dst)
	cmd.Dir = filepath.Dir(dst)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000008 | 0x00000200 | 0x08000000}
	if err := cmd.Start(); err != nil {
		write("relance: %v", err)
	}
}

func waitPid(pid uint32) {
	handle, err := windows.OpenProcess(windows.SYNCHRONIZE, false, pid)
	if err != nil {
		time.Sleep(2 * time.Second)
		return
	}
	defer windows.CloseHandle(handle)
	windows.WaitForSingleObject(handle, 30000)
}

func replaceFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".new"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	if err := os.Remove(dst); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.Rename(tmp, dst); err != nil {
		return err
	}
	return nil
}
