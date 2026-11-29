package main

import (
	"bufio"
	"crypto/subtle"
	"flag"
	"fmt"
	"hash/fnv"
	"io"
	"log"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		if err := startWorker(); err != nil {
			log.Printf("%v", err)
			fmt.Println("Appuie sur Entree pour fermer.")
			bufio.NewReader(os.Stdin).ReadBytes('\n')
			os.Exit(1)
		}
		return
	}
	switch os.Args[1] {
	case "serve":
		serve(os.Args[2:])
	case "agent":
		agent(os.Args[2:])
	case "port":
		name := ""
		if len(os.Args) > 2 {
			name = os.Args[2]
		}
		fmt.Println(portFor(name))
	default:
		log.Fatalf("commande inconnue: %s", os.Args[1])
	}
}

func portFor(name string) int {
	if name == "" {
		name, _ = os.Hostname()
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(strings.ToLower(name)))
	return 26000 + int(h.Sum32()%2000)
}

func serve(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	listen := fs.String("listen", ":35354", "adresse du contrôle")
	token := fs.String("token", "", "secret partagé avec les workers")
	files := fs.String("files", ":8090", "base HTTP des plugins et de la carte")
	api := fs.String("api", ":59971", "API des informations worker")
	baseDir := fs.String("base", "/base", "dossier des plugins")
	worldDir := fs.String("world", "/worlds", "dossier des mondes du master")
	pluginDir := fs.String("plugindata", "/plugindata", "données de joueur partagées")
	dbDSN := fs.String("db", "", "MariaDB des maisons, compétences et métiers")
	redisAddr := fs.String("redis", "", "Redis des événements de zone")
	_ = fs.Parse(args)
	if *token == "" {
		log.Fatal("token manquant")
	}
	var store *playerDB
	if *dbDSN != "" {
		opened, err := openPlayerDB(*dbDSN, *pluginDir)
		if err != nil {
			log.Fatalf("MariaDB: %v", err)
		}
		store = opened
	}
	if *redisAddr != "" {
		if _, err := redisCommand(*redisAddr, "PING"); err != nil {
			log.Printf("Redis absent: %v", err)
		} else {
			log.Printf("Redis prêt")
		}
	}
	go serveFiles(*files, *token, *baseDir, *worldDir, *pluginDir, store, *redisAddr)
	go serveAPI(*api, *token, *baseDir, *worldDir)
	ln, err := net.Listen("tcp", *listen)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("relais en écoute sur %s", *listen)
	hub := &relay{token: *token, ports: map[int]*registration{}}
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("accept: %v", err)
			continue
		}
		go hub.handle(conn)
	}
}

type relay struct {
	token string
	mu    sync.Mutex
	ports map[int]*registration
}

type registration struct {
	port      int
	ln        net.Listener
	control   net.Conn
	writer    *bufio.Writer
	writeMu   sync.Mutex
	pending   map[string]chan net.Conn
	pendingMu sync.Mutex
}

func (r *relay) handle(conn net.Conn) {
	reader := bufio.NewReader(conn)
	line, err := reader.ReadString('\n')
	if err != nil {
		conn.Close()
		return
	}
	fields := strings.Fields(strings.TrimSpace(line))
	if len(fields) < 3 || subtle.ConstantTimeCompare([]byte(fields[1]), []byte(r.token)) != 1 {
		conn.Close()
		return
	}
	switch fields[0] {
	case "REG":
		port, err := strconv.Atoi(fields[2])
		if err != nil || port < 1 || port > 65535 {
			conn.Close()
			return
		}
		if err := r.register(port, conn); err != nil {
			fmt.Fprintf(conn, "ERR %v\n", err)
			conn.Close()
			return
		}
		fmt.Fprintf(conn, "OK\n")
	case "DATA":
		if len(fields) != 4 {
			conn.Close()
			return
		}
		r.deliver(fields[2], fields[3], conn, reader)
	default:
		conn.Close()
	}
}

func (r *relay) register(port int, control net.Conn) error {
	ln, err := net.Listen("tcp", ":"+strconv.Itoa(port))
	if err != nil {
		return err
	}
	reg := &registration{
		port:    port,
		ln:      ln,
		control: control,
		writer:  bufio.NewWriter(control),
		pending: map[string]chan net.Conn{},
	}
	r.mu.Lock()
	if old := r.ports[port]; old != nil {
		old.ln.Close()
		old.control.Close()
	}
	r.ports[port] = reg
	r.mu.Unlock()
	log.Printf("worker enregistré sur le port %d", port)
	go reg.acceptLoop()
	go func() {
		io.Copy(io.Discard, control)
		r.mu.Lock()
		if r.ports[port] == reg {
			delete(r.ports, port)
		}
		r.mu.Unlock()
		ln.Close()
		log.Printf("worker parti du port %d", port)
	}()
	return nil
}

func (g *registration) acceptLoop() {
	for {
		conn, err := g.ln.Accept()
		if err != nil {
			return
		}
		go g.bridge(conn)
	}
}

func (g *registration) bridge(public net.Conn) {
	id := strconv.FormatInt(time.Now().UnixNano(), 36)
	wait := make(chan net.Conn, 1)
	g.pendingMu.Lock()
	g.pending[id] = wait
	g.pendingMu.Unlock()
	g.writeMu.Lock()
	_, err := fmt.Fprintf(g.writer, "OPEN %s\n", id)
	if err == nil {
		err = g.writer.Flush()
	}
	g.writeMu.Unlock()
	if err != nil {
		public.Close()
		return
	}
	select {
	case local := <-wait:
		splice(public, local)
	case <-time.After(10 * time.Second):
		public.Close()
	}
	g.pendingMu.Lock()
	delete(g.pending, id)
	g.pendingMu.Unlock()
}

func (r *relay) deliver(portText, id string, conn net.Conn, reader *bufio.Reader) {
	port, err := strconv.Atoi(portText)
	if err != nil {
		conn.Close()
		return
	}
	r.mu.Lock()
	reg := r.ports[port]
	r.mu.Unlock()
	if reg == nil {
		conn.Close()
		return
	}
	reg.pendingMu.Lock()
	wait := reg.pending[id]
	reg.pendingMu.Unlock()
	if wait == nil {
		conn.Close()
		return
	}
	wait <- &prefixConn{Reader: reader, Conn: conn}
}

func agent(args []string) {
	fs := flag.NewFlagSet("agent", flag.ExitOnError)
	relayAddr := fs.String("relay", "51.38.36.52:35354", "relais")
	token := fs.String("token", "", "secret")
	local := fs.String("local", "127.0.0.1:25565", "worker local")
	port := fs.Int("port", 0, "port public annoncé")
	_ = fs.Parse(args)
	if *token == "" {
		log.Fatal("token manquant")
	}
	if *port == 0 {
		*port = portFor("")
	}
	for {
		if err := runAgent(*relayAddr, *token, *local, *port); err != nil {
			log.Printf("relais: %v", err)
		}
		time.Sleep(2 * time.Second)
	}
}

func runAgent(relayAddr, token, local string, port int) error {
	control, err := net.Dial("tcp", relayAddr)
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
	log.Printf("port public %d vers %s", port, local)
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
	remote, err := net.Dial("tcp", relayAddr)
	if err != nil {
		log.Printf("data: %v", err)
		return
	}
	if _, err := fmt.Fprintf(remote, "DATA %s %d %s\n", token, port, id); err != nil {
		remote.Close()
		return
	}
	game, err := net.Dial("tcp", local)
	if err != nil {
		remote.Close()
		log.Printf("worker local: %v", err)
		return
	}
	splice(remote, game)
}

func splice(a, b net.Conn) {
	defer a.Close()
	defer b.Close()
	done := make(chan struct{}, 2)
	go func() {
		io.Copy(a, b)
		done <- struct{}{}
	}()
	go func() {
		io.Copy(b, a)
		done <- struct{}{}
	}()
	<-done
}

type prefixConn struct {
	io.Reader
	net.Conn
}

func (p *prefixConn) Read(b []byte) (int, error) {
	return p.Reader.Read(b)
}
