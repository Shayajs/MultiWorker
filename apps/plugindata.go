package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

func shareablePluginData(rel string) bool {
	rel = filepath.ToSlash(rel)
	if rel == "" || strings.Contains(rel, "..") {
		return false
	}
	switch {
	case strings.HasPrefix(rel, "Essentials/userdata/") && strings.HasSuffix(rel, ".yml"):
		return true
	case strings.HasPrefix(rel, "AuraSkills/userdata/") && strings.HasSuffix(rel, ".yml"):
		return true
	case strings.HasPrefix(rel, "Slimefun/Players/") && (strings.HasSuffix(rel, ".yml") || strings.HasSuffix(rel, ".json")):
		return true
	default:
		return false
	}
}

var pluginDataMu sync.Mutex

func (a *App) syncPluginData() {
	if !pluginDataMu.TryLock() {
		return
	}
	defer pluginDataMu.Unlock()
	request, err := http.NewRequest(http.MethodGet, baseURL+"/plugindata", nil)
	if err != nil {
		return
	}
	request.Header.Set("X-Worker-Token", relayToken)
	client := &http.Client{Timeout: 30 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return
	}
	var doc struct {
		Files []fileItem `json:"files"`
	}
	if err := json.NewDecoder(response.Body).Decode(&doc); err != nil {
		return
	}
	remote := map[string]fileItem{}
	for _, item := range doc.Files {
		remote[item.Path] = item
	}
	local := a.localPluginData()
	seen := map[string]bool{}
	for path, info := range local {
		seen[path] = true
		if time.Since(info.ModTime()) < 2*time.Second {
			continue
		}
		item, ok := remote[path]
		full := filepath.Join(a.dir, "plugins", filepath.FromSlash(path))
		hash := fileSHA256(full)
		if ok && item.SHA != "" && item.SHA == hash {
			continue
		}
		if skillFile(path) {
			body, err := os.ReadFile(full)
			if err != nil {
				continue
			}
			localScore := skillScore(body)
			if !ok {
				if a.playerOwns(path, info) {
					if err := a.pushPluginData(client, path, info); err != nil {
						a.logf("données %s: %v", path, err)
					}
				}
				continue
			}
			if localScore > item.Score+0.5 {
				if err := a.pushPluginData(client, path, info); err != nil {
					a.logf("données %s: %v", path, err)
				}
				continue
			}
			if item.Score > localScore+0.5 {
				if err := a.pullPluginData(client, item); err != nil {
					a.logf("données %s: %v", path, err)
				}
			}
			continue
		}
		if a.playerOwns(path, info) {
			if err := a.pushPluginData(client, path, info); err != nil {
				a.logf("données %s: %v", path, err)
			}
			continue
		}
		if ok && (item.SHA == "" || item.SHA != hash) {
			if err := a.pullPluginData(client, item); err != nil {
				a.logf("données %s: %v", path, err)
			}
		}
	}
	for path, item := range remote {
		if seen[path] || !shareablePluginData(path) {
			continue
		}
		if err := a.pullPluginData(client, item); err != nil {
			a.logf("données %s: %v", path, err)
		}
	}
}

func skillFile(rel string) bool {
	return strings.HasPrefix(rel, "AuraSkills/userdata/") && strings.HasSuffix(rel, ".yml")
}

func skillScore(body []byte) float64 {
	score := 0.0
	for _, line := range strings.Split(string(body), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "level:") {
			n, _ := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "level:")))
			score += float64(n) * 100000
		}
		if strings.HasPrefix(line, "xp:") {
			n, _ := strconv.ParseFloat(strings.TrimSpace(strings.TrimPrefix(line, "xp:")), 64)
			score += n
		}
	}
	return score
}

func keepLocalBackup(dir, rel string) {
	src := filepath.Join(dir, "plugins", filepath.FromSlash(rel))
	body, err := os.ReadFile(src)
	if err != nil {
		return
	}
	stamp := time.Now().UTC().Format("20060102-150405")
	target := filepath.Join(dir, "plugins", "_backup", stamp, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return
	}
	_ = os.WriteFile(target, body, 0o644)
}

func (a *App) playerOwns(rel string, info os.FileInfo) bool {
	id := strings.TrimSuffix(filepath.Base(rel), filepath.Ext(rel))
	if len(id) != 36 {
		return false
	}
	dat, err := os.Stat(filepath.Join(a.dir, "world", "playerdata", id+".dat"))
	if err != nil {
		return false
	}
	return !dat.ModTime().Add(3 * time.Minute).Before(info.ModTime())
}

func (a *App) localPluginData() map[string]os.FileInfo {
	found := map[string]os.FileInfo{}
	root := filepath.Join(a.dir, "plugins")
	roots := []string{
		"Essentials/userdata",
		"AuraSkills/userdata",
		"Slimefun/Players",
	}
	for _, rel := range roots {
		filepath.WalkDir(filepath.Join(root, filepath.FromSlash(rel)), func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			name, err := filepath.Rel(root, path)
			if err != nil {
				return nil
			}
			name = filepath.ToSlash(name)
			if !shareablePluginData(name) {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return nil
			}
			found[name] = info
			return nil
		})
	}
	return found
}

func (a *App) pushPluginData(client *http.Client, rel string, info os.FileInfo) error {
	target := filepath.Join(a.dir, "plugins", filepath.FromSlash(rel))
	body, err := os.ReadFile(target)
	if err != nil {
		return err
	}
	again, err := os.Stat(target)
	if err != nil || again.Size() != info.Size() || !again.ModTime().Equal(info.ModTime()) {
		return nil
	}
	request, err := http.NewRequest(http.MethodPut, baseURL+"/plugindata/"+rel, bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("X-Worker-Token", relayToken)
	request.Header.Set("X-File-Unix", strconv.FormatInt(info.ModTime().Unix(), 10))
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	io.Copy(io.Discard, response.Body)
	response.Body.Close()
	if response.StatusCode == http.StatusConflict {
		a.logf("niveaux gardés %s", rel)
		return nil
	}
	if response.StatusCode != http.StatusNoContent {
		return errStatus(response.Status)
	}
	a.logf("données envoyées %s", rel)
	return nil
}

func (a *App) pullPluginData(client *http.Client, item fileItem) error {
	request, err := http.NewRequest(http.MethodGet, baseURL+"/plugindata/"+item.Path, nil)
	if err != nil {
		return err
	}
	request.Header.Set("X-Worker-Token", relayToken)
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return errStatus(response.Status)
	}
	target := filepath.Join(a.dir, "plugins", filepath.FromSlash(item.Path))
	partial := target + ".new"
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	file, err := os.Create(partial)
	if err != nil {
		return err
	}
	_, err = io.Copy(file, response.Body)
	file.Close()
	if err != nil {
		os.Remove(partial)
		return err
	}
	if item.Unix > 0 {
		stamp := time.Unix(item.Unix, 0)
		_ = os.Chtimes(partial, stamp, stamp)
	}
	if skillFile(item.Path) {
		incoming, _ := os.ReadFile(partial)
		if previous, err := os.ReadFile(target); err == nil && skillScore(previous) > skillScore(incoming)+0.5 {
			os.Remove(partial)
			return nil
		}
	}
	keepLocalBackup(a.dir, item.Path)
	if err := installFile(partial, target); err != nil {
		return nil
	}
	a.logf("données reçues %s", item.Path)
	return nil
}

type statusError string

func (e statusError) Error() string { return string(e) }

func errStatus(status string) error { return statusError(status) }
