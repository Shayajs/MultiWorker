package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func (a *App) Update() string {
	a.mu.Lock()
	if a.updating {
		a.mu.Unlock()
		return "deja en cours"
	}
	version := a.remoteVersion
	sum := a.remoteSHA
	updaterVersion := a.remoteUpdater
	updaterSum := a.remoteUpdaterSHA
	workerNew := sum != "" && versionLess(workerVersion, version)
	updaterNew := updaterSum != "" && updaterSum != a.localUpdaterSHA
	if !workerNew && !updaterNew {
		a.mu.Unlock()
		return "deja a jour"
	}
	a.updating = true
	a.mu.Unlock()
	fail := func(err error) string {
		a.mu.Lock()
		a.updating = false
		a.mu.Unlock()
		a.logf("mise a jour: %v", err)
		return err.Error()
	}
	if updaterNew {
		if err := a.installUpdater(updaterVersion, updaterSum); err != nil {
			return fail(err)
		}
		a.mu.Lock()
		a.localUpdaterSHA = updaterSum
		a.mu.Unlock()
		a.logf("Update.exe remplace")
	}
	if !workerNew {
		a.mu.Lock()
		a.updating = false
		a.updateNote = "A jour"
		a.mu.Unlock()
		return "updateur a jour"
	}
	if err := a.downloadUpdate(sum); err != nil {
		return fail(err)
	}
	if err := launchUpdater(a.dir); err != nil {
		return fail(err)
	}
	a.logf("redemarrage vers %s", version)
	return "mise a jour"
}

func (a *App) considerUpdate() {
	a.mu.Lock()
	version := a.remoteVersion
	sum := a.remoteSHA
	updaterSum := a.remoteUpdaterSHA
	localUpdater := a.localUpdaterSHA
	busy := a.updating
	told := a.updateTold
	a.mu.Unlock()
	workerNew := sum != "" && versionLess(workerVersion, version)
	updaterNew := updaterSum != "" && updaterSum != localUpdater
	if busy || (!workerNew && !updaterNew) {
		return
	}
	if !told {
		a.mu.Lock()
		a.updateTold = true
		a.mu.Unlock()
		if workerNew {
			a.logf("version %s disponible", version)
		} else {
			a.logf("Update.exe plus recent")
		}
	}
}

func (a *App) installUpdater(version, want string) error {
	part := filepath.Join(a.dir, "Update.exe.part")
	request, err := http.NewRequest(http.MethodGet, baseURL+"/files/Update.exe", nil)
	if err != nil {
		return err
	}
	request.Header.Set("X-Worker-Token", relayToken)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("Update.exe %s", response.Status)
	}
	file, err := os.Create(part)
	if err != nil {
		return err
	}
	sum := sha256.New()
	if _, err := io.Copy(io.MultiWriter(file, sum), response.Body); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if got := hex.EncodeToString(sum.Sum(nil)); want != "" && got != want {
		os.Remove(part)
		return fmt.Errorf("empreinte de Update.exe differente")
	}
	dest := filepath.Join(a.dir, "Update.exe")
	if err := swapFile(part, dest); err != nil {
		return err
	}
	if version == "" {
		version = "0"
	}
	return os.WriteFile(filepath.Join(a.dir, "Update.version"), []byte(version+"\n"), 0o644)
}

func swapFile(tmp, dst string) error {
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

func fileSHA(path string) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()
	sum := sha256.New()
	if _, err := io.Copy(sum, file); err != nil {
		return ""
	}
	return hex.EncodeToString(sum.Sum(nil))
}

func (a *App) downloadUpdate(want string) error {
	next := filepath.Join(a.dir, "MWUpdate.exe")
	request, err := http.NewRequest(http.MethodGet, baseURL+"/files/MultiWorker.exe", nil)
	if err != nil {
		return err
	}
	request.Header.Set("X-Worker-Token", relayToken)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("executable %s", response.Status)
	}
	file, err := os.Create(next)
	if err != nil {
		return err
	}
	sum := sha256.New()
	if _, err := io.Copy(io.MultiWriter(file, sum), response.Body); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	got := hex.EncodeToString(sum.Sum(nil))
	if got != want {
		os.Remove(next)
		return fmt.Errorf("empreinte de l'executable differente")
	}
	return nil
}

func (a *App) currentSeed() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.worldSeed
}

func (a *App) serverRunning() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.server != nil && a.server.Process != nil
}

func (a *App) seedDiffers(seed string) bool {
	if seed == "" {
		return false
	}
	body, err := os.ReadFile(filepath.Join(a.dir, ".seed"))
	if err != nil {
		return true
	}
	return strings.TrimSpace(string(body)) != seed
}

func (a *App) resetWorld() {
	for attempt := 0; attempt < 10; attempt++ {
		failed := false
		for _, name := range []string{"world", "world_nether", "world_the_end", ".carte", "carte.index"} {
			path := filepath.Join(a.dir, name)
			if _, err := os.Stat(path); err != nil {
				continue
			}
			if err := os.RemoveAll(path); err != nil {
				failed = true
			}
		}
		if !failed {
			return
		}
		time.Sleep(300 * time.Millisecond)
	}
}

func versionLess(left, right string) bool {
	if right == "" {
		return false
	}
	a := versionParts(left)
	b := versionParts(right)
	n := len(a)
	if len(b) > n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		av, bv := 0, 0
		if i < len(a) {
			av = a[i]
		}
		if i < len(b) {
			bv = b[i]
		}
		if av < bv {
			return true
		}
		if av > bv {
			return false
		}
	}
	return false
}

func versionParts(value string) []int {
	fields := strings.Split(value, ".")
	parts := make([]int, 0, len(fields))
	for _, field := range fields {
		number, err := strconv.Atoi(field)
		if err != nil {
			number = 0
		}
		parts = append(parts, number)
	}
	return parts
}
