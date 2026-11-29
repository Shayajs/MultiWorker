package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type pluginRule struct {
	Name     string `json:"name"`
	File     string `json:"file"`
	Required bool   `json:"required"`
	Remove   bool   `json:"remove"`
	Reason   string `json:"reason"`
	SHA256   string `json:"sha256"`
}

type Settings struct {
	RAM                string `json:"ram"`
	ViaVersion         bool   `json:"viaVersion"`
	ViaBackwards       bool   `json:"viaBackwards"`
	Relay              bool   `json:"relay"`
	ViewDistance       int    `json:"viewDistance"`
	SimulationDistance int    `json:"simulationDistance"`
}

func defaultSettings() Settings {
	return Settings{
		RAM:                "2G",
		ViaVersion:         true,
		ViaBackwards:       true,
		Relay:              true,
		ViewDistance:       10,
		SimulationDistance: 6,
	}
}

func boundDistance(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func (a *App) settingsPath() string {
	return filepath.Join(a.dir, "worker-settings.json")
}

func (a *App) loadSettings() {
	settings := defaultSettings()
	if body, err := os.ReadFile(a.settingsPath()); err == nil {
		_ = json.Unmarshal(body, &settings)
	}
	settings.RAM = heapOf(settings.RAM)
	settings.ViewDistance = boundDistance(settings.ViewDistance, 2, 32)
	settings.SimulationDistance = boundDistance(settings.SimulationDistance, 2, settings.ViewDistance)
	a.mu.Lock()
	a.settings = settings
	a.mu.Unlock()
}

func (a *App) GetSettings() Settings {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.settings
}

func (a *App) SaveSettings(settings Settings) string {
	settings.RAM = heapOf(settings.RAM)
	settings.ViewDistance = boundDistance(settings.ViewDistance, 2, 32)
	settings.SimulationDistance = boundDistance(settings.SimulationDistance, 2, settings.ViewDistance)
	a.mu.Lock()
	required := append([]string{}, a.required...)
	a.mu.Unlock()
	for _, name := range required {
		if name == "ViaVersion" {
			settings.ViaVersion = true
		}
		if name == "ViaBackwards" {
			settings.ViaBackwards = true
		}
	}
	body, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err.Error()
	}
	if err := os.WriteFile(a.settingsPath(), body, 0o644); err != nil {
		return err.Error()
	}
	a.mu.Lock()
	a.settings = settings
	a.mu.Unlock()
	a.logf("paramètres enregistrés, mémoire %s", settings.RAM)
	return "enregistré"
}

func (a *App) Open() string {
	if err := exec.Command("explorer", a.dir).Start(); err != nil {
		a.logf("ouvrir: %v", err)
		return err.Error()
	}
	return a.dir
}

func (a *App) Close() {
	a.Stop()
	wailsruntime.Quit(a.ctx)
}

func (a *App) pullPolicy() {
	request, err := http.NewRequest(http.MethodGet, apiURL+"/v1/worker", nil)
	if err != nil {
		return
	}
	request.Header.Set("X-Worker-Token", relayToken)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		a.logf("api: %v", err)
		return
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		a.logf("api: %s", response.Status)
		return
	}
	var doc struct {
		WorkerVersion  string       `json:"workerVersion"`
		WorkerSHA256   string       `json:"workerSha256"`
		UpdaterVersion string       `json:"updaterVersion"`
		UpdaterSHA256  string       `json:"updaterSha256"`
		WorldSeed      string       `json:"worldSeed"`
		Plugins        []pluginRule `json:"plugins"`
		Changes        []ChangeNote `json:"changes"`
	}
	if err := json.NewDecoder(response.Body).Decode(&doc); err != nil {
		a.logf("api: %v", err)
		return
	}
	var names []string
	settings := a.currentSettings()
	forced := false
	for _, plugin := range doc.Plugins {
		if !plugin.Required {
			continue
		}
		names = append(names, plugin.Name)
		if plugin.File == "ViaVersion.jar" && !settings.ViaVersion {
			settings.ViaVersion = true
			forced = true
		}
		if plugin.File == "ViaBackwards.jar" && !settings.ViaBackwards {
			settings.ViaBackwards = true
			forced = true
		}
	}
	localUpdater := fileSHA(filepath.Join(a.dir, "Update.exe"))
	a.mu.Lock()
	previousSeed := a.worldSeed
	a.required = names
	a.rules = doc.Plugins
	a.remoteVersion = doc.WorkerVersion
	a.remoteSHA = doc.WorkerSHA256
	a.remoteUpdater = doc.UpdaterVersion
	a.remoteUpdaterSHA = doc.UpdaterSHA256
	a.localUpdaterSHA = localUpdater
	a.changes = doc.Changes
	a.worldSeed = doc.WorldSeed
	workerNew := doc.WorkerSHA256 != "" && versionLess(workerVersion, doc.WorkerVersion)
	updaterNew := doc.UpdaterSHA256 != "" && doc.UpdaterSHA256 != localUpdater
	if workerNew || updaterNew {
		a.updateNote = "Installer"
	} else {
		a.updateNote = "A jour"
	}
	a.mu.Unlock()
	if doc.WorldSeed != "" && doc.WorldSeed != previousSeed {
		a.logf("seed %s", doc.WorldSeed)
	}
	if forced {
		a.SaveSettings(settings)
		a.logf("plugins obligatoires réactivés")
	}
	if doc.WorkerVersion != "" && doc.WorkerVersion != workerVersion {
		a.logf("la base demande le worker %s, celui-ci est %s", doc.WorkerVersion, workerVersion)
	}
	a.dropRemoved()
	a.report()
	a.considerUpdate()
}

func (a *App) dropRemoved() {
	for _, rule := range a.ruleCopy() {
		if !rule.Remove || rule.File == "" {
			continue
		}
		for _, dir := range []string{"plugins", "plugins-off"} {
			path := filepath.Join(a.dir, dir, rule.File)
			if _, err := os.Stat(path); err != nil {
				continue
			}
			if err := os.Remove(path); err != nil {
				a.logf("retrait %s: %v", rule.File, err)
				continue
			}
			a.logf("retire %s", rule.File)
		}
	}
}

func (a *App) report() {
	body, err := json.Marshal(map[string]any{
		"name":    a.name,
		"port":    a.port,
		"version": workerVersion,
	})
	if err != nil {
		return
	}
	request, err := http.NewRequest(http.MethodPost, apiURL+"/v1/report", strings.NewReader(string(body)))
	if err != nil {
		return
	}
	request.Header.Set("X-Worker-Token", relayToken)
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return
	}
	response.Body.Close()
}

func (a *App) requireJars() error {
	a.mu.Lock()
	rules := append([]pluginRule{}, a.rules...)
	a.mu.Unlock()
	for _, rule := range rules {
		if !rule.Required || rule.File == "" {
			continue
		}
		path := filepath.Join(a.dir, "plugins", rule.File)
		if _, err := os.Stat(path); err != nil {
			return fmt.Errorf("plugin obligatoire manquant: %s", rule.File)
		}
		if rule.SHA256 != "" && fileSHA256(path) != rule.SHA256 {
			return fmt.Errorf("plugin obligatoire incorrect: %s", rule.File)
		}
	}
	return nil
}

func (a *App) currentSettings() Settings {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.settings
}

func (a *App) applyTools(settings Settings) {
	plugins := filepath.Join(a.dir, "plugins")
	off := filepath.Join(a.dir, "plugins-off")
	_ = os.MkdirAll(plugins, 0o755)
	_ = os.MkdirAll(off, 0o755)
	place(settings.ViaVersion, plugins, off, "ViaVersion.jar")
	place(settings.ViaBackwards, plugins, off, "ViaBackwards.jar")
	for _, rule := range a.ruleCopy() {
		if rule.Required && rule.File != "" {
			place(true, plugins, off, rule.File)
		}
	}
}

func (a *App) ruleCopy() []pluginRule {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]pluginRule{}, a.rules...)
}

func (a *App) hashFor(path string) string {
	for _, rule := range a.ruleCopy() {
		if rule.SHA256 != "" && (path == "plugins/"+rule.File || path == rule.File) {
			return rule.SHA256
		}
	}
	return ""
}

func fileSHA256(path string) string {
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

func place(enabled bool, plugins, off, name string) {
	from, to := filepath.Join(off, name), filepath.Join(plugins, name)
	if !enabled {
		from, to = to, from
	}
	if _, err := os.Stat(from); err == nil {
		_ = os.Rename(from, to)
	}
}

func heapOf(ram string) string {
	switch ram {
	case "1G", "2G", "4G", "8G":
		return ram
	default:
		return "2G"
	}
}
