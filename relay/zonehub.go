package main

import (
	"strings"
	"sync"
	"time"
)

type zoneHub struct {
	mu   sync.Mutex
	want map[string]map[string]time.Time
	buf  map[string][]string
	wait map[string]chan struct{}
}

func newZoneHub() *zoneHub {
	return &zoneHub{
		want: map[string]map[string]time.Time{},
		buf:  map[string][]string{},
		wait: map[string]chan struct{}{},
	}
}

func safeName(name string) bool {
	if name == "" || len(name) > 64 {
		return false
	}
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			continue
		}
		return false
	}
	return true
}

func (h *zoneHub) setMode(receiver, sender, mode string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	peers := h.want[receiver]
	if peers == nil {
		peers = map[string]time.Time{}
		h.want[receiver] = peers
	}
	if mode == "direct" {
		peers[sender] = time.Now().Add(8 * time.Second)
		return
	}
	delete(peers, sender)
}

func (h *zoneHub) directSenders(receiver string) []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := time.Now()
	var names []string
	for sender, until := range h.want[receiver] {
		if until.After(now) {
			names = append(names, sender)
		}
	}
	return names
}

func (h *zoneHub) listeners(sender string) []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := time.Now()
	var names []string
	for receiver, peers := range h.want {
		if until, ok := peers[sender]; ok && until.After(now) {
			names = append(names, receiver)
		}
	}
	return names
}

func (h *zoneHub) push(sender string, lines []string) {
	if sender == "" || len(lines) == 0 {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	now := time.Now()
	for receiver, peers := range h.want {
		until, ok := peers[sender]
		if !ok || !until.After(now) {
			continue
		}
		h.buf[receiver] = append(h.buf[receiver], lines...)
		if len(h.buf[receiver]) > 2000 {
			h.buf[receiver] = h.buf[receiver][len(h.buf[receiver])-2000:]
		}
		if ch, waiting := h.wait[receiver]; waiting {
			select {
			case ch <- struct{}{}:
			default:
			}
		}
	}
}

func (h *zoneHub) take(receiver string, wait time.Duration) string {
	h.mu.Lock()
	if lines := h.buf[receiver]; len(lines) > 0 {
		delete(h.buf, receiver)
		h.mu.Unlock()
		return strings.Join(lines, "\n")
	}
	ch := make(chan struct{}, 1)
	h.wait[receiver] = ch
	h.mu.Unlock()
	if wait > 0 {
		select {
		case <-ch:
		case <-time.After(wait):
		}
	}
	h.mu.Lock()
	if h.wait[receiver] == ch {
		delete(h.wait, receiver)
	}
	lines := h.buf[receiver]
	delete(h.buf, receiver)
	h.mu.Unlock()
	return strings.Join(lines, "\n")
}
