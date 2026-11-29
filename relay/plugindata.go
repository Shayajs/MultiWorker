package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"log"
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
	case strings.HasPrefix(rel, "AuraSkills/userdata/") && strings.HasSuffix(rel, ".yml"):
		return true
	case strings.HasPrefix(rel, "Slimefun/Players/") && (strings.HasSuffix(rel, ".yml") || strings.HasSuffix(rel, ".json")):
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
		item := fileItem{Path: rel, Size: info.Size(), Unix: info.ModTime().Unix(), SHA: fileSHA(path)}
		if skillFile(rel) {
			if body, err := os.ReadFile(path); err == nil {
				item.Score = skillScore(body)
			}
		}
		items = append(items, item)
		return nil
	})
	if items == nil {
		items = []fileItem{}
	}
	return items
}

func pluginFiles(dir string, store *playerDB) ([]fileItem, error) {
	if store != nil {
		return store.list()
	}
	return listPluginData(dir), nil
}

func servePluginData(w http.ResponseWriter, r *http.Request, dir, rel string, store *playerDB) {
	rel = filepath.ToSlash(filepath.Clean("/" + rel)[1:])
	if !shareablePluginData(rel) {
		http.NotFound(w, r)
		return
	}
	if store != nil {
		body, unix, ok, err := store.read(rel)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("X-File-Unix", strconv.FormatInt(unix, 10))
		w.Write(body)
		return
	}
	target := filepath.Join(dir, filepath.FromSlash(rel))
	if !inside(dir, target) {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, target)
}

func savePluginData(w http.ResponseWriter, r *http.Request, dir, rel string, store *playerDB) {
	rel = filepath.ToSlash(filepath.Clean("/" + rel)[1:])
	if !shareablePluginData(rel) {
		http.Error(w, "interdit", http.StatusForbidden)
		return
	}
	target := filepath.Join(dir, filepath.FromSlash(rel))
	if dir != "" && !inside(dir, target) {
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
	unix := time.Now().Unix()
	if raw := r.Header.Get("X-File-Unix"); raw != "" {
		if n, err := strconv.ParseInt(raw, 10, 64); err == nil && n > 0 {
			unix = n
		}
	}
	if store != nil {
		err := store.save(rel, body, unix)
		if errors.Is(err, errLowerScore) {
			http.Error(w, "niveaux plus bas", http.StatusConflict)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if err := writePluginFile(dir, rel, body, unix); err != nil {
			log.Printf("copie fichier %s: %v", rel, err)
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if previous, err := os.ReadFile(target); err == nil {
		keepPluginBackup(dir, rel, previous)
		if skillFile(rel) && skillScore(body)+0.5 < skillScore(previous) {
			http.Error(w, "niveaux plus bas", http.StatusConflict)
			return
		}
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := writePluginFile(dir, rel, body, unix); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writePluginFile(dir, rel string, body []byte, unix int64) error {
	if dir == "" {
		return nil
	}
	target := filepath.Join(dir, filepath.FromSlash(rel))
	if !inside(dir, target) {
		return errors.New("interdit")
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	partial := target + ".new"
	if err := os.WriteFile(partial, body, 0o644); err != nil {
		return err
	}
	stamp := time.Unix(unix, 0)
	_ = os.Chtimes(partial, stamp, stamp)
	if err := os.Rename(partial, target); err != nil {
		os.Remove(partial)
		return err
	}
	return nil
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

func keepPluginBackup(dir, rel string, body []byte) {
	stamp := time.Now().UTC().Format("20060102-150405")
	target := filepath.Join(dir, "_backup", stamp, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return
	}
	_ = os.WriteFile(target, body, 0o644)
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

func inside(root, target string) bool {
	root = filepath.Clean(root)
	target = filepath.Clean(target)
	return target == root || strings.HasPrefix(target, root+string(os.PathSeparator))
}
