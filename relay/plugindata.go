package main

import (
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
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

func listPluginData(dir string) []fileItem {
	var items []fileItem
	filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if !shareablePluginData(rel) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		items = append(items, fileItem{Path: rel, Size: info.Size(), Unix: info.ModTime().Unix()})
		return nil
	})
	if items == nil {
		items = []fileItem{}
	}
	return items
}

func servePluginData(w http.ResponseWriter, r *http.Request, dir, rel string) {
	rel = filepath.ToSlash(filepath.Clean("/" + rel)[1:])
	if !shareablePluginData(rel) {
		http.NotFound(w, r)
		return
	}
	target := filepath.Join(dir, filepath.FromSlash(rel))
	if !inside(dir, target) {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, target)
}

func savePluginData(w http.ResponseWriter, r *http.Request, dir, rel string) {
	rel = filepath.ToSlash(filepath.Clean("/" + rel)[1:])
	if !shareablePluginData(rel) {
		http.Error(w, "interdit", http.StatusForbidden)
		return
	}
	target := filepath.Join(dir, filepath.FromSlash(rel))
	if !inside(dir, target) {
		http.Error(w, "interdit", http.StatusForbidden)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20+1))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if len(body) > 4<<20 {
		http.Error(w, "trop gros", http.StatusRequestEntityTooLarge)
		return
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	partial := target + ".new"
	if err := os.WriteFile(partial, body, 0o644); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	unix := time.Now().Unix()
	if raw := r.Header.Get("X-File-Unix"); raw != "" {
		if n, err := strconv.ParseInt(raw, 10, 64); err == nil && n > 0 {
			unix = n
		}
	}
	stamp := time.Unix(unix, 0)
	_ = os.Chtimes(partial, stamp, stamp)
	if err := os.Rename(partial, target); err != nil {
		os.Remove(partial)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func inside(root, target string) bool {
	root = filepath.Clean(root)
	target = filepath.Clean(target)
	return target == root || strings.HasPrefix(target, root+string(os.PathSeparator))
}
