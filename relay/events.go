package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type zoneEvent struct {
	From    string `json:"from"`
	ID      int64  `json:"id"`
	World   string `json:"world"`
	X       int    `json:"x"`
	Y       int    `json:"y"`
	Z       int    `json:"z"`
	Kind    string `json:"kind"`
	Payload string `json:"payload"`
}

type zonePull struct {
	World  string      `json:"world"`
	Chunks []zoneChunk `json:"chunks"`
}

type zoneChunk struct {
	CX    int   `json:"cx"`
	CZ    int   `json:"cz"`
	After int64 `json:"after"`
}

type zoneBatch struct {
	From   string      `json:"from"`
	Blocks []zoneEvent `json:"blocks"`
}

func chunkKey(prefix, world string, cx, cz int) string {
	return fmt.Sprintf("%s:%s:%d:%d", prefix, world, cx, cz)
}

func cleanText(value string) string {
	value = strings.ReplaceAll(value, "\t", " ")
	value = strings.ReplaceAll(value, "\n", " ")
	return value
}

func validWorld(world string) bool {
	return world != "" && len(world) <= 64 && !strings.ContainsAny(world, ":\t\n")
}

func rememberBlocks(addr, from string, blocks []zoneEvent) error {
	type group struct {
		world  string
		cx, cz int
		fields []string
		deaths []zoneEvent
	}
	groups := map[string]*group{}
	var order []string
	for _, block := range blocks {
		if !validWorld(block.World) {
			continue
		}
		if block.Kind != "block" && block.Kind != "death" && block.Kind != "cart" {
			continue
		}
		cx, cz := block.X>>4, block.Z>>4
		key := chunkKey("blk", block.World, cx, cz)
		item := groups[key]
		if item == nil {
			item = &group{world: block.World, cx: cx, cz: cz}
			groups[key] = item
			order = append(order, key)
		}
		if block.Kind == "death" {
			item.deaths = append(item.deaths, block)
			continue
		}
		if block.Kind == "cart" {
			id, _, _ := strings.Cut(cleanText(block.Payload), " ")
			if id == "" {
				continue
			}
			item.fields = append(item.fields, "c:"+id, cleanText(block.Payload))
			continue
		}
		item.fields = append(item.fields, fmt.Sprintf("%d,%d,%d", block.X, block.Y, block.Z), cleanText(block.Payload))
	}
	if len(order) == 0 {
		return nil
	}
	var commands [][]string
	incrIndex := map[string]int{}
	for _, key := range order {
		item := groups[key]
		ver := chunkKey("ver", item.world, item.cx, item.cz)
		if len(item.fields) > 0 {
			command := append([]string{"HSET", key}, item.fields...)
			commands = append(commands, command)
			commands = append(commands, []string{"EXPIRE", key, "900"})
		}
		incrIndex[key] = len(commands)
		commands = append(commands, []string{"INCR", ver})
		commands = append(commands, []string{"EXPIRE", ver, "900"})
	}
	replies, err := redisBatch(addr, commands)
	if err != nil {
		return err
	}
	var lines []string
	var deaths [][]string
	for _, key := range order {
		item := groups[key]
		version := replies[incrIndex[key]].number
		if replies[incrIndex[key]].kind == '$' {
			version, _ = strconv.ParseInt(replies[incrIndex[key]].text, 10, 64)
		}
		for i := 0; i+1 < len(item.fields); i += 2 {
			if strings.HasPrefix(item.fields[i], "c:") {
				lines = append(lines, strings.Join([]string{
					item.world,
					strconv.Itoa(item.cx),
					strconv.Itoa(item.cz),
					strconv.FormatInt(version, 10),
					"cart",
					"0", "0", "0",
					item.fields[i+1],
				}, "\t"))
				continue
			}
			parts := strings.Split(item.fields[i], ",")
			if len(parts) != 3 {
				continue
			}
			lines = append(lines, strings.Join([]string{
				item.world,
				strconv.Itoa(item.cx),
				strconv.Itoa(item.cz),
				strconv.FormatInt(version, 10),
				"block",
				parts[0], parts[1], parts[2],
				item.fields[i+1],
			}, "\t"))
		}
		die := chunkKey("die", item.world, item.cx, item.cz)
		for _, death := range item.deaths {
			record := strings.Join([]string{
				strconv.FormatInt(version, 10),
				"death",
				strconv.Itoa(death.X),
				strconv.Itoa(death.Y),
				strconv.Itoa(death.Z),
				cleanText(death.Payload),
			}, "\t")
			deaths = append(deaths, []string{"RPUSH", die, record})
			lines = append(lines, strings.Join([]string{
				item.world,
				strconv.Itoa(item.cx),
				strconv.Itoa(item.cz),
				record,
			}, "\t"))
		}
		if len(item.deaths) > 0 {
			deaths = append(deaths, []string{"LTRIM", die, "-40", "-1"})
			deaths = append(deaths, []string{"EXPIRE", die, "900"})
		}
	}
	if len(deaths) > 0 {
		if _, err := redisBatch(addr, deaths); err != nil {
			return err
		}
	}
	zones.push(from, lines)
	return nil
}

func pullEvents(addr string, pull zonePull) (string, error) {
	if len(pull.Chunks) == 0 {
		return "", nil
	}
	commands := make([][]string, 0, len(pull.Chunks))
	for _, chunk := range pull.Chunks {
		commands = append(commands, []string{"GET", chunkKey("ver", pull.World, chunk.CX, chunk.CZ)})
	}
	versions, err := redisBatch(addr, commands)
	if err != nil {
		return "", err
	}
	var follow [][]string
	type chosen struct {
		chunk zoneChunk
		ver   int64
	}
	var picked []chosen
	for i, chunk := range pull.Chunks {
		version := int64(0)
		if i < len(versions) {
			version, _ = strconv.ParseInt(versions[i].text, 10, 64)
			if versions[i].kind == ':' {
				version = versions[i].number
			}
		}
		if version <= chunk.After {
			continue
		}
		picked = append(picked, chosen{chunk: chunk, ver: version})
		follow = append(follow,
			[]string{"HGETALL", chunkKey("blk", pull.World, chunk.CX, chunk.CZ)},
			[]string{"LRANGE", chunkKey("die", pull.World, chunk.CX, chunk.CZ), "0", "-1"},
		)
	}
	if len(follow) == 0 {
		return "", nil
	}
	bodies, err := redisBatch(addr, follow)
	if err != nil {
		return "", err
	}
	var lines []string
	for i, item := range picked {
		hash := bodies[i*2]
		for n := 0; n+1 < len(hash.items); n += 2 {
			if strings.HasPrefix(hash.items[n].text, "c:") {
				lines = append(lines, strings.Join([]string{
					strconv.Itoa(item.chunk.CX),
					strconv.Itoa(item.chunk.CZ),
					strconv.FormatInt(item.ver, 10),
					"cart",
					"0", "0", "0",
					cleanText(hash.items[n+1].text),
				}, "\t"))
				continue
			}
			parts := strings.Split(hash.items[n].text, ",")
			if len(parts) != 3 {
				continue
			}
			lines = append(lines, strings.Join([]string{
				strconv.Itoa(item.chunk.CX),
				strconv.Itoa(item.chunk.CZ),
				strconv.FormatInt(item.ver, 10),
				"block",
				parts[0], parts[1], parts[2],
				cleanText(hash.items[n+1].text),
			}, "\t"))
		}
		deaths := bodies[i*2+1]
		for _, death := range deaths.items {
			fields := strings.Split(death.text, "\t")
			if len(fields) < 6 {
				continue
			}
			id, _ := strconv.ParseInt(fields[0], 10, 64)
			if id <= item.chunk.After {
				continue
			}
			lines = append(lines, strings.Join([]string{
				strconv.Itoa(item.chunk.CX),
				strconv.Itoa(item.chunk.CZ),
				fields[0], fields[1], fields[2], fields[3], fields[4], fields[5],
			}, "\t"))
		}
	}
	return strings.Join(lines, "\n"), nil
}

var zones = newZoneHub()

func serveEvents(mux *http.ServeMux, token, addr string) {
	mux.HandleFunc("/events", func(w http.ResponseWriter, r *http.Request) {
		if !allowed(r, token) {
			http.Error(w, "interdit", http.StatusUnauthorized)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "méthode", http.StatusMethodNotAllowed)
			return
		}
		if addr == "" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		var event zoneEvent
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil || json.Unmarshal(body, &event) != nil || !validWorld(event.World) {
			http.Error(w, "mal formé", http.StatusBadRequest)
			return
		}
		if event.From != "" && !safeName(event.From) {
			http.Error(w, "mal formé", http.StatusBadRequest)
			return
		}
		if event.Kind != "block" && event.Kind != "death" && event.Kind != "cart" {
			http.Error(w, "mal formé", http.StatusBadRequest)
			return
		}
		if err := rememberBlocks(addr, event.From, []zoneEvent{event}); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/events/batch", func(w http.ResponseWriter, r *http.Request) {
		if !allowed(r, token) {
			http.Error(w, "interdit", http.StatusUnauthorized)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "méthode", http.StatusMethodNotAllowed)
			return
		}
		var batch zoneBatch
		body, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
		if err != nil || json.Unmarshal(body, &batch) != nil || (batch.From != "" && !safeName(batch.From)) {
			http.Error(w, "mal formé", http.StatusBadRequest)
			return
		}
		if len(batch.Blocks) > 2000 {
			batch.Blocks = batch.Blocks[:2000]
		}
		if addr != "" {
			if err := rememberBlocks(addr, batch.From, batch.Blocks); err != nil {
				http.Error(w, err.Error(), http.StatusBadGateway)
				return
			}
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/events/pull", func(w http.ResponseWriter, r *http.Request) {
		if !allowed(r, token) {
			http.Error(w, "interdit", http.StatusUnauthorized)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "méthode", http.StatusMethodNotAllowed)
			return
		}
		var pull zonePull
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil || json.Unmarshal(body, &pull) != nil || !validWorld(pull.World) {
			http.Error(w, "mal formé", http.StatusBadRequest)
			return
		}
		if len(pull.Chunks) > 80 {
			pull.Chunks = pull.Chunks[:80]
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if addr == "" {
			return
		}
		text, err := pullEvents(addr, pull)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		_, _ = io.WriteString(w, text)
	})
	mux.HandleFunc("/zone/mode", func(w http.ResponseWriter, r *http.Request) {
		if !allowed(r, token) {
			http.Error(w, "interdit", http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodGet {
			server := r.URL.Query().Get("me")
			if !safeName(server) {
				http.Error(w, "mal formé", http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = io.WriteString(w, strings.Join(zones.listeners(server), "\n"))
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "méthode", http.StatusMethodNotAllowed)
			return
		}
		var body struct {
			Me   string `json:"me"`
			Peer string `json:"peer"`
			Mode string `json:"mode"`
		}
		raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<16))
		if err != nil || json.Unmarshal(raw, &body) != nil || !safeName(body.Me) || !safeName(body.Peer) {
			http.Error(w, "mal formé", http.StatusBadRequest)
			return
		}
		if body.Mode != "direct" && body.Mode != "lot" {
			http.Error(w, "mal formé", http.StatusBadRequest)
			return
		}
		zones.setMode(body.Me, body.Peer, body.Mode)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/zone/direct", func(w http.ResponseWriter, r *http.Request) {
		if !allowed(r, token) {
			http.Error(w, "interdit", http.StatusUnauthorized)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "méthode", http.StatusMethodNotAllowed)
			return
		}
		var body struct {
			Me string `json:"me"`
		}
		raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<16))
		if err != nil || json.Unmarshal(raw, &body) != nil || !safeName(body.Me) {
			http.Error(w, "mal formé", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, zones.take(body.Me, 20*time.Second))
	})
}
