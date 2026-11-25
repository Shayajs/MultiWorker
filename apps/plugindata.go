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
	case rel == "Essentials/warps.yml":
		return true
	case strings.HasPrefix(rel, "Essentials/warps/") && strings.HasSuffix(rel, ".yml"):
		return true
	case strings.HasPrefix(rel, "AuraSkills/userdata/") && strings.HasSuffix(rel, ".yml"):
		return true
	case strings.HasPrefix(rel, "AuraSkills/regiondata/") && strings.HasSuffix(rel, ".asrg"):
		return true
	case strings.HasPrefix(rel, "Slimefun/Players/") && (strings.HasSuffix(rel, ".yml") || strings.HasSuffix(rel, ".json")):
		return true
	case rel == "BreweryX/brewery-data.yml":
		return true
	case rel == "Elevator/data.dat":
		return true
	case rel == "GSit/data/data.yml":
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
	for path, info := range local {
		item, ok := remote[path]
		if ok && item.Unix >= info.ModTime().Unix() && item.Size == info.Size() {
			continue
		}
		if time.Since(info.ModTime()) < 2*time.Second {
			continue
		}
		if err := a.pushPluginData(client, path, info); err != nil {
			a.logf("données %s: %v", path, err)
		}
	}
	for path, item := range remote {
		info, ok := local[path]
		if ok && info.ModTime().Unix() >= item.Unix {
			continue
		}
		if err := a.pullPluginData(client, item); err != nil {
			a.logf("données %s: %v", path, err)
		}
	}
}

func (a *App) localPluginData() map[string]os.FileInfo {
	found := map[string]os.FileInfo{}
	root := filepath.Join(a.dir, "plugins")
	roots := []string{
		"Essentials/userdata",
		"Essentials/warps",
		"AuraSkills/userdata",
		"AuraSkills/regiondata",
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
	for _, rel := range []string{"Essentials/warps.yml", "BreweryX/brewery-data.yml", "Elevator/data.dat", "GSit/data/data.yml"} {
		info, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
		if err == nil && !info.IsDir() {
			found[rel] = info
		}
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
	if err := installFile(partial, target); err != nil {
		return nil
	}
	a.logf("données reçues %s", item.Path)
	return nil
}

type statusError string

func (e statusError) Error() string { return string(e) }

func errStatus(status string) error { return statusError(status) }
