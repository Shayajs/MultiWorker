package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const apiVersion = "0.5.8"

type pluginRule struct {
	Name     string `json:"name"`
	File     string `json:"file"`
	Required bool   `json:"required"`
	Remove   bool   `json:"remove"`
	Reason   string `json:"reason"`
	SHA256   string `json:"sha256,omitempty"`
}

type workerReport struct {
	Name    string `json:"name"`
	Port    int    `json:"port"`
	Version string `json:"version"`
	Seen    int64  `json:"seen"`
}

type workerAPI struct {
	API           string         `json:"api"`
	WorkerVersion string         `json:"workerVersion"`
	WorkerSHA256  string         `json:"workerSha256"`
	WorldSeed     string         `json:"worldSeed"`
	OnlineMode    bool           `json:"onlineMode"`
	Master        string         `json:"master"`
	Relay         string         `json:"relay"`
	Files         string         `json:"files"`
	Plugins       []pluginRule   `json:"plugins"`
	Workers       []workerReport `json:"workers"`
}

var (
	reportMu sync.Mutex
	reports  = map[string]workerReport{}
)

func serveAPI(addr, token, baseDir, worldDir string) {
	body := func() workerAPI {
		rules := loadPluginRules(baseDir)
		for i := range rules {
			rules[i].SHA256 = fileSHA256(filepath.Join(baseDir, rules[i].File))
		}
		return workerAPI{
			API:           apiVersion,
			WorkerVersion: apiVersion,
			WorkerSHA256:  fileSHA256(filepath.Join(baseDir, "MultiWorker.exe")),
			WorldSeed:     readWorldSeed(filepath.Join(worldDir, "world", "level.dat")),
			OnlineMode:    true,
			Master:        "51.38.36.52:35353",
			Relay:         "51.38.36.52:35354",
			Files:         "http://51.38.36.52:8090",
			Plugins:       rules,
			Workers:       currentReports(),
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/worker", func(w http.ResponseWriter, r *http.Request) {
		if !allowed(r, token) {
			http.Error(w, "interdit", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(body())
	})
	mux.HandleFunc("/v1/report", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !allowed(r, token) {
			http.Error(w, "interdit", http.StatusUnauthorized)
			return
		}
		var report workerReport
		if err := json.NewDecoder(r.Body).Decode(&report); err != nil || report.Name == "" {
			http.Error(w, "invalide", http.StatusBadRequest)
			return
		}
		report.Seen = time.Now().Unix()
		reportMu.Lock()
		reports[report.Name] = report
		reportMu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/v1/players", func(w http.ResponseWriter, r *http.Request) {
		if !allowed(r, token) {
			http.Error(w, "interdit", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(struct {
			Players []string `json:"players"`
		}{Players: playingNow()})
	})
	log.Printf("api workers sur %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Printf("api workers: %v", err)
	}
}

func currentReports() []workerReport {
	now := time.Now().Unix()
	reportMu.Lock()
	defer reportMu.Unlock()
	out := make([]workerReport, 0, len(reports))
	for name, report := range reports {
		if now-report.Seen > 90 {
			delete(reports, name)
			continue
		}
		out = append(out, report)
	}
	return out
}

func loadPluginRules(baseDir string) []pluginRule {
	body, err := os.ReadFile(filepath.Join(baseDir, "plugins.json"))
	if err != nil {
		log.Printf("plugins.json illisible: %v", err)
		return nil
	}
	var rules []pluginRule
	if err := json.Unmarshal(body, &rules); err != nil {
		log.Printf("plugins.json invalide: %v", err)
		return nil
	}
	return rules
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
