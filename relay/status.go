package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"sort"
	"strconv"
	"sync"
	"time"
)

func playingNow() []string {
	playMu.Lock()
	if time.Since(playCache.at) < 4*time.Second {
		names := append([]string(nil), playCache.names...)
		playMu.Unlock()
		return names
	}
	playMu.Unlock()
	reports := currentReports()
	found := make([][]string, len(reports))
	var wg sync.WaitGroup
	for i, report := range reports {
		if report.Port <= 0 {
			continue
		}
		wg.Add(1)
		go func(i, port int) {
			defer wg.Done()
			names, err := statusPlayers("127.0.0.1", port)
			if err != nil {
				return
			}
			found[i] = names
		}(i, report.Port)
	}
	wg.Wait()
	seen := map[string]bool{}
	names := make([]string, 0)
	for _, list := range found {
		for _, name := range list {
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			names = append(names, name)
		}
	}
	sort.Strings(names)
	playMu.Lock()
	playCache.at = time.Now()
	playCache.names = names
	playMu.Unlock()
	return names
}

var (
	playMu    sync.Mutex
	playCache struct {
		at    time.Time
		names []string
	}
)

func statusPlayers(host string, port int) ([]string, error) {
	dialer := net.Dialer{Timeout: 1200 * time.Millisecond}
	conn, err := dialer.Dial("tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(1500 * time.Millisecond))
	hostBytes := []byte(host)
	payload := append(varInt(763), varInt(len(hostBytes))...)
	payload = append(payload, hostBytes...)
	payload = append(payload, byte(port>>8), byte(port))
	payload = append(payload, varInt(1)...)
	if _, err := conn.Write(packet(0, payload)); err != nil {
		return nil, err
	}
	if _, err := conn.Write(packet(0, nil)); err != nil {
		return nil, err
	}
	reader := bufio.NewReader(conn)
	length, err := readVarInt(reader)
	if err != nil {
		return nil, err
	}
	if length < 2 || length > 1<<20 {
		return nil, fmt.Errorf("réponse trop grande")
	}
	body := make([]byte, length)
	if _, err := io.ReadFull(reader, body); err != nil {
		return nil, err
	}
	packetReader := bytes.NewReader(body)
	if _, err := readVarInt(packetReader); err != nil {
		return nil, err
	}
	size, err := readVarInt(packetReader)
	if err != nil {
		return nil, err
	}
	raw := make([]byte, size)
	if _, err := io.ReadFull(packetReader, raw); err != nil {
		return nil, err
	}
	var doc struct {
		Players struct {
			Sample []struct {
				Name string `json:"name"`
			} `json:"sample"`
		} `json:"players"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(doc.Players.Sample))
	for _, player := range doc.Players.Sample {
		if player.Name != "" {
			names = append(names, player.Name)
		}
	}
	return names, nil
}

func packet(id int, payload []byte) []byte {
	body := append(varInt(id), payload...)
	return append(varInt(len(body)), body...)
}

func varInt(value int) []byte {
	u := uint32(value)
	out := make([]byte, 0, 5)
	for {
		b := byte(u & 0x7f)
		u >>= 7
		if u != 0 {
			b |= 0x80
		}
		out = append(out, b)
		if u == 0 {
			return out
		}
	}
}

func readVarInt(r io.ByteReader) (int, error) {
	var num int
	for i := 0; i < 5; i++ {
		b, err := r.ReadByte()
		if err != nil {
			return 0, err
		}
		num |= int(b&0x7f) << (7 * i)
		if b&0x80 == 0 {
			return num, nil
		}
	}
	return 0, fmt.Errorf("varint")
}
