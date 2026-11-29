package main

import (
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

type App struct {
	test     bool
	stop     bool
	pid      int
	src      string
	dst      string
	elevated bool
	mu       sync.Mutex
	percent  int
	note     string
}

func (a *App) startup(context.Context) {
	go a.run()
}

func (a *App) Percent() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.percent
}

func (a *App) Note() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.note
}

func (a *App) set(percent int, note string) {
	a.mu.Lock()
	a.percent = percent
	if note != "" {
		a.note = note
	}
	a.mu.Unlock()
}

func (a *App) run() {
	if a.test {
		a.play()
		a.open(filepath.Join(filepath.Dir(currentExe()), "MultiWorker.exe"))
		os.Exit(0)
	}
	if a.src == "" || a.dst == "" {
		a.set(0, "parametres manquants")
		return
	}
	if a.stop {
		a.set(5, "arret")
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		cmd := exec.CommandContext(ctx, a.dst, "--shutdown")
		cmd.Dir = filepath.Dir(a.dst)
		_ = cmd.Run()
		cancel()
	}
	a.set(6, "arret de java")
	endJava(filepath.Dir(a.dst))
	a.set(8, "attente de la fenetre")
	waitPid(uint32(a.pid))
	a.set(15, "copie")
	var err error
	for attempt := 0; attempt < 40; attempt++ {
		err = copyFile(a.src, a.dst, func(done, total int64) {
			if total <= 0 {
				return
			}
			a.set(15+int(done*70/total), "")
		})
		if err == nil {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	if err != nil && !a.elevated {
		a.set(15, "demande d elevation")
		if relaunchElevated() == nil {
			os.Exit(0)
		}
	}
	if err != nil {
		a.set(15, "copie refusee")
		return
	}
	a.set(100, "ouverture")
	a.open(a.dst)
	os.Exit(0)
}

func (a *App) play() {
	for i := 0; i <= 100; i++ {
		a.set(i, "")
		time.Sleep(30 * time.Millisecond)
	}
}

func (a *App) open(path string) {
	cmd := exec.Command(path)
	cmd.Dir = filepath.Dir(path)
	showWindow(cmd)
	_ = cmd.Start()
}

func currentExe() string {
	path, err := os.Executable()
	if err != nil {
		return ""
	}
	return path
}

func copyFile(src, dst string, tick func(int64, int64)) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	tmp := dst + ".new"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	buf := make([]byte, 64*1024)
	var done int64
	for {
		n, readErr := in.Read(buf)
		if n > 0 {
			if _, err := out.Write(buf[:n]); err != nil {
				out.Close()
				return err
			}
			done += int64(n)
			tick(done, info.Size())
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			out.Close()
			return readErr
		}
	}
	if err := out.Close(); err != nil {
		return err
	}
	return swapIn(tmp, dst)
}

func swapIn(tmp, dst string) error {
	backup := dst + ".bak"
	if _, err := os.Stat(dst); err == nil {
		_ = os.Remove(backup)
		if err := os.Rename(dst, backup); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.Rename(tmp, dst); err != nil {
		if _, statErr := os.Stat(backup); statErr == nil {
			_ = os.Rename(backup, dst)
		}
		return err
	}
	os.Remove(backup)
	return nil
}
