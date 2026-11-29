package main

import (
	"net"
	"os"
	"time"
)

const controlAddr = "127.0.0.1:47631"

func (a *App) serveControl() {
	ln, err := net.Listen("tcp", controlAddr)
	if err != nil {
		return
	}
	defer ln.Close()
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		a.handleControl(conn)
	}
}

func (a *App) handleControl(conn net.Conn) {
	defer conn.Close()
	buf := make([]byte, 32)
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	n, _ := conn.Read(buf)
	if n < 8 || string(buf[:8]) != "shutdown" {
		return
	}
	a.Stop()
	_, _ = conn.Write([]byte("ok\n"))
	if a.ctx != nil {
		wailsruntimeQuit(a)
	}
	go func() {
		time.Sleep(200 * time.Millisecond)
		os.Exit(0)
	}()
}

func shutdownInstance() {
	conn, err := net.DialTimeout("tcp", controlAddr, time.Second)
	if err != nil {
		os.Exit(0)
	}
	defer conn.Close()
	_, _ = conn.Write([]byte("shutdown\n"))
	_ = conn.SetReadDeadline(time.Now().Add(40 * time.Second))
	buf := make([]byte, 8)
	_, _ = conn.Read(buf)
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		probe, err := net.DialTimeout("tcp", controlAddr, 200*time.Millisecond)
		if err != nil {
			return
		}
		probe.Close()
		time.Sleep(200 * time.Millisecond)
	}
}
