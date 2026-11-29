package main

import (
	"archive/zip"
	"encoding/json"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

type fileItem struct {
	Path  string  `json:"path"`
	Size  int64   `json:"size"`
	Unix  int64   `json:"unix"`
	SHA   string  `json:"sha,omitempty"`
	Score float64 `json:"score,omitempty"`
}

type fileManifest struct {
	Plugins   []fileItem `json:"plugins"`
	Regions   []fileItem `json:"regions"`
	WorldUnix int64      `json:"worldUnix"`
	WorldZip  int64      `json:"worldZip"`
	WorldSeed string     `json:"worldSeed"`
}

func serveFiles(addr, token, baseDir, worldDir, pluginDir string, store *playerDB, redisAddr string) {
	mux := http.NewServeMux()
	serveEvents(mux, token, redisAddr)
	serveMWMC(mux, token)
	mux.HandleFunc("/manifest", func(w http.ResponseWriter, r *http.Request) {
		if !allowed(r, token) {
			http.Error(w, "interdit", http.StatusUnauthorized)
			return
		}
		body, err := json.Marshal(buildManifest(baseDir, worldDir))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	})
	mux.HandleFunc("/world.zip", func(w http.ResponseWriter, r *http.Request) {
		if !allowed(r, token) {
			http.Error(w, "interdit", http.StatusUnauthorized)
			return
		}
		path, _, unix, seed, err := ensureWorldZip(worldDir)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("X-World-Unix", strconv.FormatInt(unix, 10))
		w.Header().Set("X-World-Seed", seed)
		http.ServeFile(w, r, path)
	})
	if pluginDir != "" || store != nil {
		if pluginDir != "" {
			_ = os.MkdirAll(pluginDir, 0o755)
		}
		mux.HandleFunc("/plugindata", func(w http.ResponseWriter, r *http.Request) {
			if !allowed(r, token) {
				http.Error(w, "interdit", http.StatusUnauthorized)
				return
			}
			if r.Method != http.MethodGet {
				http.Error(w, "méthode", http.StatusMethodNotAllowed)
				return
			}
			items, err := pluginFiles(pluginDir, store)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			body, err := json.Marshal(struct {
				Files []fileItem `json:"files"`
			}{Files: items})
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write(body)
		})
		mux.HandleFunc("/plugindata/", func(w http.ResponseWriter, r *http.Request) {
			if !allowed(r, token) {
				http.Error(w, "interdit", http.StatusUnauthorized)
				return
			}
			rel := strings.TrimPrefix(r.URL.Path, "/plugindata/")
			switch r.Method {
			case http.MethodGet:
				servePluginData(w, r, pluginDir, rel, store)
			case http.MethodPut:
				savePluginData(w, r, pluginDir, rel, store)
			default:
				http.Error(w, "méthode", http.StatusMethodNotAllowed)
			}
		})
	}
	mux.HandleFunc("/files/", func(w http.ResponseWriter, r *http.Request) {
		if !allowed(r, token) {
			http.Error(w, "interdit", http.StatusUnauthorized)
			return
		}
		rel := strings.TrimPrefix(r.URL.Path, "/files/")
		rel = filepath.Clean("/" + rel)[1:]
		var root string
		switch {
		case rel == "MultiWorker.exe" || rel == "Update.exe":
			root = baseDir
		case strings.HasPrefix(rel, "plugins/"):
			root = baseDir
			rel = strings.TrimPrefix(rel, "plugins/")
		case strings.HasPrefix(rel, "world"):
			root = worldDir
		default:
			http.NotFound(w, r)
			return
		}
		target := filepath.Join(root, filepath.FromSlash(rel))
		if !strings.HasPrefix(filepath.Clean(target), filepath.Clean(root)+string(os.PathSeparator)) && filepath.Clean(target) != filepath.Clean(root) {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, target)
	})
	log.Printf("base HTTP sur %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Printf("base HTTP: %v", err)
	}
}

func allowed(r *http.Request, token string) bool {
	return r.Header.Get("X-Worker-Token") == token
}

func buildManifest(baseDir, worldDir string) fileManifest {
	manifest := fileManifest{}
	entries, _ := os.ReadDir(baseDir)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".jar") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		manifest.Plugins = append(manifest.Plugins, fileItem{
			Path: "plugins/" + entry.Name(),
			Size: info.Size(),
			Unix: info.ModTime().Unix(),
		})
	}
	var newest int64
	filepath.WalkDir(worldDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		name := d.Name()
		if !includeInMap(path, name) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		if info.ModTime().Unix() > newest {
			newest = info.ModTime().Unix()
		}
		rel, err := filepath.Rel(worldDir, path)
		if err != nil {
			return nil
		}
		manifest.Regions = append(manifest.Regions, fileItem{
			Path: filepath.ToSlash(rel),
			Size: info.Size(),
			Unix: info.ModTime().Unix(),
		})
		return nil
	})
	manifest.WorldUnix = newest
	manifest.WorldSeed = readWorldSeed(filepath.Join(worldDir, "world", "level.dat"))
	if info, err := os.Stat(zipPath()); err == nil {
		manifest.WorldZip = info.Size()
	}
	return manifest
}

var zipMu sync.Mutex

func zipPath() string {
	return filepath.Join(os.TempDir(), "multiworker-world.zip")
}

func ensureWorldZip(worldDir string) (string, int64, int64, string, error) {
	zipMu.Lock()
	defer zipMu.Unlock()
	newest := int64(0)
	var files []string
	filepath.WalkDir(worldDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !includeInMap(path, d.Name()) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		if info.ModTime().Unix() > newest {
			newest = info.ModTime().Unix()
		}
		files = append(files, path)
		return nil
	})
	dest := zipPath()
	seed := readWorldSeed(filepath.Join(worldDir, "world", "level.dat"))
	cachedSeed := ""
	if body, err := os.ReadFile(dest + ".seed"); err == nil {
		cachedSeed = strings.TrimSpace(string(body))
	}
	if info, err := os.Stat(dest); err == nil && info.ModTime().Unix() >= newest && newest > 0 && cachedSeed == seed {
		return dest, info.Size(), newest, seed, nil
	}
	tmp := dest + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return "", 0, 0, "", err
	}
	zw := zip.NewWriter(out)
	for _, path := range files {
		rel, err := filepath.Rel(worldDir, path)
		if err != nil {
			zw.Close()
			out.Close()
			return "", 0, 0, "", err
		}
		header, err := zw.Create(filepath.ToSlash(rel))
		if err != nil {
			zw.Close()
			out.Close()
			return "", 0, 0, "", err
		}
		in, err := os.Open(path)
		if err != nil {
			zw.Close()
			out.Close()
			return "", 0, 0, "", err
		}
		_, err = io.Copy(header, in)
		in.Close()
		if err != nil {
			zw.Close()
			out.Close()
			return "", 0, 0, "", err
		}
	}
	if err := zw.Close(); err != nil {
		out.Close()
		return "", 0, 0, "", err
	}
	if err := out.Close(); err != nil {
		return "", 0, 0, "", err
	}
	if err := os.Rename(tmp, dest); err != nil {
		return "", 0, 0, "", err
	}
	_ = os.WriteFile(dest+".seed", []byte(seed), 0o644)
	info, err := os.Stat(dest)
	if err != nil {
		return "", 0, 0, "", err
	}
	log.Printf("carte zip %d octets, repère %d, seed %s", info.Size(), newest, seed)
	return dest, info.Size(), newest, seed, nil
}

func includeInMap(path, name string) bool {
	if strings.Contains(filepath.ToSlash(path), "/entities/") {
		return false
	}
	return strings.HasSuffix(name, ".mca") || name == "level.dat"
}
