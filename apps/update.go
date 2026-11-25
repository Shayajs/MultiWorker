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

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) Update() string {
	a.mu.Lock()
	if a.updating {
		a.mu.Unlock()
		return "deja en cours"
	}
	version := a.remoteVersion
	sum := a.remoteSHA
	if version == "" || sum == "" {
		a.mu.Unlock()
		return "base sans executable"
	}
	if !versionLess(workerVersion, version) {
		a.mu.Unlock()
		return "deja a jour"
	}
	a.updating = true
	a.mu.Unlock()
	if err := a.downloadUpdate(sum); err != nil {
		a.mu.Lock()
		a.updating = false
		a.mu.Unlock()
		a.logf("mise a jour: %v", err)
		return err.Error()
	}
	a.Stop()
	if err := launchUpdater(a.dir); err != nil {
		a.mu.Lock()
		a.updating = false
		a.mu.Unlock()
		a.logf("mise a jour: %v", err)
		return err.Error()
	}
	a.logf("redemarrage vers %s", version)
	if a.ctx != nil {
		wailsruntime.Quit(a.ctx)
	}
	return "mise a jour"
}

func (a *App) considerUpdate() {
	a.mu.Lock()
	version := a.remoteVersion
	sum := a.remoteSHA
	busy := a.updating
	told := a.updateTold
	if busy || sum == "" || !versionLess(workerVersion, version) {
		a.mu.Unlock()
		return
	}
	if !told {
		a.updateTold = true
	}
	a.mu.Unlock()
	if !told {
		a.logf("version %s disponible", version)
	}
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
