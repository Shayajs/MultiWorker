package main

import (
	"bufio"
	"fmt"
	"hash/fnv"
	"io"
	"net"
	"strings"
	"time"
)

func portFor(name string) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(strings.ToLower(name)))
	return 26000 + int(h.Sum32()%2000)
}

func runAgent(relayAddr, token, local string, port int) error {
	control, err := net.DialTimeout("tcp", relayAddr, 8*time.Second)
	if err != nil {
		return err
	}
	defer control.Close()
	fmt.Fprintf(control, "REG %s %d\n", token, port)
	reader := bufio.NewReader(control)
	line, err := reader.ReadString('\n')
	if err != nil {
		return err
	}
	if strings.TrimSpace(line) != "OK" {
		return fmt.Errorf("refus: %s", strings.TrimSpace(line))
	}
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return err
		}
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) == 2 && fields[0] == "OPEN" {
			go openData(relayAddr, token, local, port, fields[1])
		}
	}
}

func openData(relayAddr, token, local string, port int, id string) {
	remote, err := net.DialTimeout("tcp", relayAddr, 8*time.Second)
	if err != nil {
		return
	}
	if _, err := fmt.Fprintf(remote, "DATA %s %d %s\n", token, port, id); err != nil {
		remote.Close()
		return
	}
	game, err := net.DialTimeout("tcp", local, 8*time.Second)
	if err != nil {
		remote.Close()
		return
	}
	defer remote.Close()
	defer game.Close()
	done := make(chan struct{}, 2)
	go func() { io.Copy(remote, game); done <- struct{}{} }()
	go func() { io.Copy(game, remote); done <- struct{}{} }()
	<-done
}
