package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
)

type masterCall struct {
	id     int
	server string
	op     string
	text   string
}

type masterCalls struct {
	mu   sync.Mutex
	next int
	list []masterCall
	seen map[string]int
}

func newMasterCalls() *masterCalls {
	return &masterCalls{seen: map[string]int{}}
}

func (m *masterCalls) add(server, op, text string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.next++
	m.list = append(m.list, masterCall{id: m.next, server: server, op: op, text: text})
	if len(m.list) > 50 {
		m.list = m.list[len(m.list)-50:]
	}
}

func (m *masterCalls) take(server string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	after := m.seen[server]
	var lines []string
	last := after
	for _, call := range m.list {
		if call.id <= after {
			continue
		}
		if call.server != "" && call.server != server {
			continue
		}
		text := strings.ReplaceAll(call.text, "\t", " ")
		text = strings.ReplaceAll(text, "\n", " ")
		lines = append(lines, call.op+"\t"+text)
		if call.id > last {
			last = call.id
		}
	}
	m.seen[server] = last
	return strings.Join(lines, "\n")
}

func serveMWMC(mux *http.ServeMux, token string) {
	calls := newMasterCalls()
	mux.HandleFunc("/mwmc", func(w http.ResponseWriter, r *http.Request) {
		if !allowed(r, token) {
			http.Error(w, "interdit", http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodGet {
			server := r.URL.Query().Get("server")
			if !safeName(server) {
				http.Error(w, "mal formé", http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = io.WriteString(w, calls.take(server))
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "méthode", http.StatusMethodNotAllowed)
			return
		}
		var body struct {
			Server string `json:"server"`
			Op     string `json:"op"`
			Text   string `json:"text"`
		}
		raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<16))
		if err != nil || json.Unmarshal(raw, &body) != nil {
			http.Error(w, "mal formé", http.StatusBadRequest)
			return
		}
		if body.Server != "" && !safeName(body.Server) {
			http.Error(w, "mal formé", http.StatusBadRequest)
			return
		}
		if body.Op != "info" && body.Op != "hold" && body.Op != "release" {
			http.Error(w, "mal formé", http.StatusBadRequest)
			return
		}
		calls.add(body.Server, body.Op, body.Text)
		w.WriteHeader(http.StatusNoContent)
	})
}
