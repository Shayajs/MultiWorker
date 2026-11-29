package main

import (
	"archive/zip"
	"bufio"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	masterAddress = "51.38.36.52:35353"
	relayAddress  = "51.38.36.52:35354"
	relayToken    = "1a4a50fd6f96fc85a7c12183d9ab8fa6"
	publicHost    = "51.38.36.52"
	baseURL       = "http://51.38.36.52:8090"
	workerJar     = "multipaper-1.20.1-52.jar"
	workerVersion = "0.8.5"
	apiURL        = "http://51.38.36.52:59971"
)

type PluginInfo struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

type ServerLink struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}

type ChangeNote struct {
	Version string `json:"version"`
	Text    string `json:"text"`
}

type Status struct {
	Name     string       `json:"name"`
	Version  string       `json:"version"`
	Address  string       `json:"address"`
	Servers  []ServerLink `json:"servers"`
	Server   string       `json:"server"`
	Sync     string       `json:"sync"`
	Required string       `json:"required"`
	Plugins  []PluginInfo `json:"plugins"`
	Update   string       `json:"update"`
	Changes  []ChangeNote `json:"changes"`
	Players  string       `json:"players"`
	Note     string       `json:"note"`
	Log      string       `json:"log"`
	Seed     string       `json:"seed"`
}

type App struct {
	ctx              context.Context
	dir              string
	name             string
	port             int
	mu               sync.Mutex
	server           *exec.Cmd
	stdin            io.WriteCloser
	sync             string
	lines            []string
	libs             bool
	agentStarted     bool
	syncing          bool
	settings         Settings
	required         []string
	rules            []pluginRule
	remoteVersion    string
	remoteSHA        string
	remoteUpdater    string
	remoteUpdaterSHA string
	localUpdaterSHA  string
	changes          []ChangeNote
	worldSeed        string
	childJob         uintptr
	updateNote       string
	updateTold       bool
	updating         bool
	fileIndex        map[string]string
	playersText      string
}

func NewApp() *App {
	dir, err := os.Executable()
	if err != nil {
		dir = "."
	} else {
		dir = filepath.Dir(dir)
	}
	name, _ := os.Hostname()
	if name == "" {
		name = "worker"
	}
	app := &App{
		dir:  dir,
		name: name,
		port: portFor(name),
		sync: "en attente",
	}
	app.loadSettings()
	return app
}

func shareLinks(port int) []ServerLink {
	links := []ServerLink{{Name: "Java, ce PC", Address: fmt.Sprintf("localhost:%d", port)}}
	ifaces, err := net.Interfaces()
	if err != nil {
		return links
	}
	seen := map[string]bool{}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipnet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipnet.IP.To4()
			if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
				continue
			}
			text := ip.String()
			if seen[text] {
				continue
			}
			seen[text] = true
			links = append(links,
				ServerLink{Name: "Java, maison", Address: fmt.Sprintf("%s:%d", text, port)},
				ServerLink{Name: "Bedrock", Address: text + ":19132"},
			)
		}
	}
	return links
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	go a.serveControl()
	go func() {
		for {
			if err := a.syncBase(); err != nil {
				a.logf("synchro: %v", err)
			}
			time.Sleep(20 * time.Second)
		}
	}()
	go func() {
		for {
			a.fetchPlayers()
			time.Sleep(5 * time.Second)
		}
	}()
	go func() {
		time.Sleep(8 * time.Second)
		for {
			a.syncPluginData()
			time.Sleep(20 * time.Second)
		}
	}()
}

func (a *App) Status() Status {
	a.mu.Lock()
	defer a.mu.Unlock()
	state := "arrêté"
	if a.server != nil && a.server.Process != nil {
		if a.libs {
			state = "bibliotheques"
		} else {
			state = "en cours"
		}
	}
	tail := a.lines
	if len(tail) > 80 {
		tail = tail[len(tail)-80:]
	}
	plugins := make([]PluginInfo, 0, len(a.rules))
	for _, rule := range a.rules {
		if rule.Name == "" || rule.Remove {
			continue
		}
		plugins = append(plugins, PluginInfo{Name: rule.Name, Reason: rule.Reason})
	}
	links := shareLinks(a.port)
	return Status{
		Name:     a.name,
		Version:  workerVersion,
		Address:  links[0].Address,
		Servers:  links,
		Server:   state,
		Sync:     a.sync,
		Required: strings.Join(a.required, ", "),
		Plugins:  plugins,
		Update:   a.updateNote,
		Changes:  append([]ChangeNote(nil), a.changes...),
		Players:  a.playersText,
		Note:     "Monde 1.20.1. Un client plus recent peut afficher des artefacts. Le client 1.20.1 les enleve.",
		Log:      strings.Join(tail, "\n"),
		Seed:     a.worldSeed,
	}
}

func (a *App) Start() string {
	a.mu.Lock()
	if a.server != nil && a.server.Process != nil {
		a.mu.Unlock()
		return "déjà démarré"
	}
	a.mu.Unlock()
	if err := a.launch(); err != nil {
		a.logf("démarrage: %v", err)
		return err.Error()
	}
	return "démarré"
}

func wailsruntimeQuit(a *App) {
	if a.ctx != nil {
		wailsruntime.Quit(a.ctx)
	}
}

func (a *App) Stop() string {
	a.mu.Lock()
	cmd := a.server
	in := a.stdin
	a.server = nil
	a.mu.Unlock()
	if cmd != nil && cmd.Process != nil {
		if in != nil {
			_, _ = io.WriteString(in, "save-all\n")
			time.Sleep(3 * time.Second)
		}
		cmd.Process.Kill()
	}
	releaseChildren(a)
	reapBedrock(a.dir)
	a.logf("worker arrêté")
	return "arrêté"
}

func (a *App) Sync() string {
	go func() {
		if err := a.syncBase(); err != nil {
			a.logf("synchro: %v", err)
		}
	}()
	return "synchro lancée"
}

func (a *App) launch() error {
	for {
		a.mu.Lock()
		busy := a.syncing
		a.mu.Unlock()
		if !busy {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	a.pullPolicy()
	a.applyPending()
	if a.seedDiffers(a.currentSeed()) {
		if err := a.syncBase(); err != nil {
			return err
		}
	}
	if a.seedDiffers(a.currentSeed()) {
		return fmt.Errorf("carte du nouveau seed pas encore reçue")
	}
	java, err := ensureJava(a.dir)
	if err != nil {
		return err
	}
	if err := ensureFile(filepath.Join(a.dir, workerJar), "https://api.multipaper.io/v2/projects/multipaper/versions/1.20.1/builds/52/downloads/"+workerJar); err != nil {
		return err
	}
	prepareConfigs(a.dir)
	openSpawners(a.dir)
	settings := a.currentSettings()
	a.applyTools(settings)
	if err := a.requireJars(); err != nil {
		return err
	}
	a.mu.Lock()
	startAgent := settings.Relay && !a.agentStarted
	if startAgent {
		a.agentStarted = true
	}
	a.mu.Unlock()
	if startAgent {
		go func() {
			local := fmt.Sprintf("127.0.0.1:%d", a.port)
			for {
				if err := runAgent(relayAddress, relayToken, local, a.port); err != nil {
					a.logf("relais: %v", err)
				}
				time.Sleep(2 * time.Second)
			}
		}()
	}
	args := []string{
		"-Xms1G", "-Xmx" + settings.RAM,
		"-DbungeecordName=" + a.name,
		"-DmultipaperMasterAddress=" + masterAddress,
		"-Dserver.address=" + publicHost,
		"-Dproperties.online-mode=true",
		"-Dproperties.allow-flight=true",
		fmt.Sprintf("-Dproperties.server-port=%d", a.port),
		"-Dproperties.motd=Worker-" + a.name,
		fmt.Sprintf("-Dproperties.view-distance=%d", settings.ViewDistance),
		fmt.Sprintf("-Dproperties.simulation-distance=%d", settings.SimulationDistance),
		"-jar", workerJar, "nogui",
	}
	if agent := pdcAgent(a.dir); agent != "" {
		args = append([]string{"-javaagent:" + agent}, args...)
	}
	fixElevator(a.dir)
	reapBedrock(a.dir)
	if portTaken(a.port) {
		return fmt.Errorf("le port %d est deja pris", a.port)
	}
	cmd := exec.Command(java, args...)
	cmd.Dir = a.dir
	hideWindow(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return err
	}
	holdChildren(a, cmd.Process)
	a.mu.Lock()
	a.server = cmd
	a.stdin = stdin
	a.libs = false
	a.mu.Unlock()
	a.logf("worker %s sur localhost:%d, mémoire %s, rendu %d, simulation %d", a.name, a.port, settings.RAM, settings.ViewDistance, settings.SimulationDistance)
	go func() {
		defer stdin.Close()
		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 64*1024), 1024*1024)
		askedSpawners := false
		ops := map[string]bool{}
		for scanner.Scan() {
			line := scanner.Text()
			if !askedSpawners && strings.Contains(line, "silkspawners setup") {
				askedSpawners = true
				_, _ = io.WriteString(stdin, "silkspawners setup\n")
				a.logf("spawners ouverts a tous")
			}
			if name := localPlayer(line); name != "" && !ops[name] {
				ops[name] = true
				_, _ = io.WriteString(stdin, "op "+name+"\n")
				a.logf("%s est administrateur de ce serveur", name)
			}
			a.observeServer(line)
		}
		cmd.Wait()
		releaseChildren(a)
		reapBedrock(a.dir)
		a.mu.Lock()
		if a.server == cmd {
			a.server = nil
			a.stdin = nil
			a.libs = false
		}
		a.mu.Unlock()
		a.logf("le processus du worker s'est arrêté")
	}()
	return nil
}

var localJoin = regexp.MustCompile(`([A-Za-z0-9_]{1,16})\[/127\.0\.0\.1:\d+\] logged in`)

func portTaken(port int) bool {
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return true
	}
	ln.Close()
	return false
}

func localPlayer(line string) string {
	found := localJoin.FindStringSubmatch(line)
	if found == nil {
		return ""
	}
	return found[1]
}

func (a *App) syncBase() error {
	a.mu.Lock()
	if a.syncing {
		a.mu.Unlock()
		return nil
	}
	a.syncing = true
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		a.syncing = false
		a.mu.Unlock()
	}()
	a.pullPolicy()
	a.setSync("lecture de la base")
	request, err := http.NewRequest(http.MethodGet, baseURL+"/manifest", nil)
	if err != nil {
		return err
	}
	request.Header.Set("X-Worker-Token", relayToken)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		a.setSync("base injoignable")
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		a.setSync("base refuse")
		return fmt.Errorf("manifeste %s", response.Status)
	}
	var manifest struct {
		Plugins   []fileItem `json:"plugins"`
		Regions   []fileItem `json:"regions"`
		WorldUnix int64      `json:"worldUnix"`
		WorldSeed string     `json:"worldSeed"`
	}
	if err := json.NewDecoder(response.Body).Decode(&manifest); err != nil {
		return err
	}
	if manifest.WorldSeed != "" {
		a.mu.Lock()
		a.worldSeed = manifest.WorldSeed
		a.mu.Unlock()
	}
	if a.seedDiffers(manifest.WorldSeed) {
		if a.serverRunning() {
			a.logf("nouveau seed %s, arret du serveur pour remplacer la carte", manifest.WorldSeed)
			a.Stop()
			time.Sleep(700 * time.Millisecond)
		}
		a.resetWorld()
		a.logf("carte locale effacee, seed %s", manifest.WorldSeed)
		if manifest.WorldSeed != "" {
			_ = os.WriteFile(filepath.Join(a.dir, ".seed"), []byte(manifest.WorldSeed), 0o644)
		}
	}
	a.loadIndex()
	a.applyPending()
	items := manifest.Plugins
	for _, rule := range a.ruleCopy() {
		if !rule.Required || rule.File == "" {
			continue
		}
		path := "plugins/" + rule.File
		found := false
		for _, item := range items {
			if item.Path == path {
				found = true
				break
			}
		}
		if !found {
			items = append(items, fileItem{Path: path, Size: -1})
		}
	}
	items = append(items, manifest.Regions...)
	a.setSync(fmt.Sprintf("0/%d", len(items)))
	var done int
	var wg sync.WaitGroup
	slots := make(chan struct{}, 8)
	var mu sync.Mutex
	for _, item := range items {
		item := item
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-slots }()
			if err := a.fetch(item); err != nil {
				a.logf("%s: %v", item.Path, err)
			}
			mu.Lock()
			done++
			current := done
			mu.Unlock()
			a.setSync(fmt.Sprintf("%d/%d", current, len(items)))
		}()
	}
	wg.Wait()
	a.prunePlugins(manifest.Plugins)
	a.pruneMap(manifest.Regions)
	if seed := a.currentSeed(); seed != "" {
		a.setSync(seed)
	} else {
		a.setSync(fmt.Sprintf("à jour (%d)", len(items)))
	}
	a.logf("synchro terminée, %d fichiers", len(items))
	a.mu.Lock()
	running := a.server != nil && a.server.Process != nil
	a.mu.Unlock()
	if !running {
		a.applyTools(a.currentSettings())
	}
	return nil
}

type fileItem struct {
	Path  string  `json:"path"`
	Size  int64   `json:"size"`
	Unix  int64   `json:"unix"`
	SHA   string  `json:"sha,omitempty"`
	Score float64 `json:"score,omitempty"`
}

func (a *App) pruneMap(regions []fileItem) {
	keep := make(map[string]bool, len(regions))
	for _, item := range regions {
		keep[filepath.Clean(filepath.FromSlash(item.Path))] = true
	}
	for _, root := range []string{"world", "world_nether", "world_the_end"} {
		base := filepath.Join(a.dir, root)
		filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			name := d.Name()
			if !strings.HasSuffix(name, ".mca") && name != "level.dat" {
				return nil
			}
			if strings.Contains(filepath.ToSlash(path), "/entities/") {
				return nil
			}
			rel, err := filepath.Rel(a.dir, path)
			if err != nil {
				return nil
			}
			rel = filepath.Clean(rel)
			if keep[rel] {
				return nil
			}
			if err := os.Remove(path); err == nil {
				a.logf("retire %s", filepath.ToSlash(rel))
			}
			return nil
		})
	}
}

func (a *App) fetch(item fileItem) error {
	for _, rule := range a.ruleCopy() {
		if rule.Remove && item.Path == "plugins/"+rule.File {
			return nil
		}
	}
	target := filepath.Join(a.dir, filepath.FromSlash(item.Path))
	partial := target + ".new"
	want := a.hashFor(item.Path)
	if info, err := os.Stat(target); err == nil && (item.Size < 0 || info.Size() == item.Size) {
		if want != "" && fileSHA256(target) == want {
			a.remember(item)
			os.Remove(partial)
			return nil
		}
		if want == "" && (a.fileCurrent(info, item) || (item.Unix > 0 && !a.indexed(item.Path))) {
			if item.Unix > 0 && !a.indexed(item.Path) {
				a.remember(item)
			}
			os.Remove(partial)
			return nil
		}
	}
	if info, err := os.Stat(partial); err == nil && (item.Size < 0 || info.Size() == item.Size) && (want == "" || fileSHA256(partial) == want) {
		return a.finishFetch(item, partial, target, false)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	request, err := http.NewRequest(http.MethodGet, baseURL+"/files/"+item.Path, nil)
	if err != nil {
		return err
	}
	request.Header.Set("X-Worker-Token", relayToken)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%s", response.Status)
	}
	file, err := os.Create(partial)
	if err != nil {
		return err
	}
	_, err = io.Copy(file, response.Body)
	file.Close()
	if err != nil {
		os.Remove(partial)
		return err
	}
	if want != "" && fileSHA256(partial) != want {
		os.Remove(partial)
		return fmt.Errorf("empreinte différente")
	}
	return a.finishFetch(item, partial, target, true)
}

func (a *App) finishFetch(item fileItem, partial, target string, fresh bool) error {
	if item.Unix > 0 {
		stamp := time.Unix(item.Unix, 0)
		_ = os.Chtimes(partial, stamp, stamp)
	}
	if err := installFile(partial, target); err != nil {
		if fresh && strings.HasPrefix(item.Path, "plugins/") {
			a.logf("éteins puis démarre pour charger %s", item.Path)
		}
		return nil
	}
	a.remember(item)
	a.logf("reçu %s", item.Path)
	a.mu.Lock()
	running := a.server != nil && a.server.Process != nil
	a.mu.Unlock()
	if running && strings.HasPrefix(item.Path, "plugins/") {
		a.logf("éteins puis démarre pour charger %s", item.Path)
	}
	return nil
}

func (a *App) applyPending() {
	for _, dir := range []string{"plugins", "plugins-off"} {
		root := filepath.Join(a.dir, dir)
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(name, ".jar.new") {
				continue
			}
			src := filepath.Join(root, name)
			dst := strings.TrimSuffix(src, ".new")
			if err := installFile(src, dst); err != nil {
				continue
			}
			a.logf("reçu %s", filepath.ToSlash(filepath.Join(dir, strings.TrimSuffix(name, ".new"))))
		}
	}
}

func (a *App) prunePlugins(plugins []fileItem) {
	keep := map[string]bool{}
	for _, item := range plugins {
		if strings.HasPrefix(item.Path, "plugins/") {
			keep[filepath.Base(item.Path)] = true
		}
	}
	for _, rule := range a.ruleCopy() {
		if rule.File == "" {
			continue
		}
		if rule.Remove {
			delete(keep, rule.File)
			continue
		}
		if rule.Required {
			keep[rule.File] = true
		}
	}
	for _, dir := range []string{"plugins", "plugins-off"} {
		root := filepath.Join(a.dir, dir)
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(name, ".jar") || keep[name] {
				continue
			}
			if err := os.Remove(filepath.Join(root, name)); err != nil {
				a.logf("retrait %s: %v", name, err)
				continue
			}
			a.logf("retire %s", name)
		}
	}
}

func installFile(src, dst string) error {
	if err := os.Rename(src, dst); err == nil {
		return nil
	}
	if err := os.Remove(dst); err != nil && !os.IsNotExist(err) {
		return err
	}
	return os.Rename(src, dst)
}

func (a *App) loadIndex() {
	index := map[string]string{}
	body, err := os.ReadFile(filepath.Join(a.dir, "carte.index"))
	if err == nil {
		for _, line := range strings.Split(string(body), "\n") {
			path, stamp, ok := strings.Cut(line, "\t")
			if ok && path != "" {
				index[path] = stamp
			}
		}
	}
	a.mu.Lock()
	a.fileIndex = index
	a.mu.Unlock()
}

func (a *App) indexed(path string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.fileIndex == nil {
		return false
	}
	_, ok := a.fileIndex[path]
	return ok
}

func (a *App) fileCurrent(info os.FileInfo, item fileItem) bool {
	if item.Size >= 0 && info.Size() != item.Size {
		return false
	}
	if item.Unix <= 0 {
		return true
	}
	a.mu.Lock()
	stamp := ""
	if a.fileIndex != nil {
		stamp = a.fileIndex[item.Path]
	}
	a.mu.Unlock()
	return stamp == fmt.Sprintf("%d\t%d", item.Size, item.Unix)
}

func (a *App) remember(item fileItem) {
	if item.Unix <= 0 {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.fileIndex == nil {
		a.fileIndex = map[string]string{}
	}
	a.fileIndex[item.Path] = fmt.Sprintf("%d\t%d", item.Size, item.Unix)
	var body strings.Builder
	for path, stamp := range a.fileIndex {
		body.WriteString(path)
		body.WriteByte('\t')
		body.WriteString(stamp)
		body.WriteByte('\n')
	}
	_ = os.WriteFile(filepath.Join(a.dir, "carte.index"), []byte(body.String()), 0o644)
}

func (a *App) setSync(text string) {
	a.mu.Lock()
	a.sync = text
	a.mu.Unlock()
}

func (a *App) observeServer(line string) {
	if strings.Contains(line, "Invalid cookie header") || strings.Contains(line, "set-cookie:") {
		return
	}
	library := strings.Contains(line, "SpigotLibraryLoader") && (strings.Contains(line, "Downloading ") || strings.Contains(line, "Loaded library"))
	library = library || strings.Contains(line, "Downloaded library ")
	if library {
		a.mu.Lock()
		first := !a.libs
		a.libs = true
		a.mu.Unlock()
		if first {
			a.logf("téléchargement des bibliothèques")
		}
		return
	}
	if strings.Contains(line, "Done (") {
		a.mu.Lock()
		a.libs = false
		a.mu.Unlock()
	}
	a.logf("%s", line)
}

func fixElevator(dir string) {
	path := filepath.Join(dir, "plugins", "Elevator", "config.yml")
	body, err := os.ReadFile(path)
	if err != nil {
		return
	}
	next := strings.ReplaceAll(string(body), "ParticleType: WITCH", "ParticleType: SPELL_WITCH")
	if next != string(body) {
		_ = os.WriteFile(path, []byte(next), 0o644)
	}
}

func openSpawners(dir string) {
	root := filepath.Join(dir, "plugins")
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != "config.yml" {
			return nil
		}
		if !strings.Contains(strings.ToLower(path), "silkspawners") {
			return nil
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		text := string(body)
		next := strings.ReplaceAll(text, "disableDestroy: false", "disableDestroy: true")
		next = strings.ReplaceAll(next, "disablePlace: false", "disablePlace: true")
		next = strings.ReplaceAll(next, "disableChange: false", "disableChange: true")
		if next != text {
			_ = os.WriteFile(path, []byte(next), 0o644)
		}
		return nil
	})
}

func replaceYAMLValue(text, key, value string) string {
	pattern := regexp.MustCompile(`(?m)^(\s*` + regexp.QuoteMeta(key) + `:\s*)\S+`)
	if pattern.MatchString(text) {
		return pattern.ReplaceAllString(text, "${1}"+value)
	}
	return text
}

func writeZoneConfig(dir string) {
	path := filepath.Join(dir, "plugins", "Zone", "config.yml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	text := fmt.Sprintf("base: %s\ntoken: %s\n", baseURL, relayToken)
	_ = os.WriteFile(path, []byte(text), 0o600)
}

func softenMobs(dir string) {
	path := filepath.Join(dir, "plugins", "LevelledMobs", "rules.yml")
	body, err := os.ReadFile(path)
	if err != nil {
		return
	}
	next := strings.Replace(string(body), "ringed-tiers: 750", "ringed-tiers: 1500", 1)
	if next != string(body) {
		_ = os.WriteFile(path, []byte(next), 0o644)
	}
}

func (a *App) logf(format string, args ...any) {
	line := fmt.Sprintf(format, args...)
	a.mu.Lock()
	a.lines = append(a.lines, line)
	if len(a.lines) > 400 {
		a.lines = a.lines[len(a.lines)-400:]
	}
	a.mu.Unlock()
}

//go:embed server-icon.png
var serverIcon []byte

func writeLink(dir string) {
	path := filepath.Join(dir, "plugins", "MultiWorker", "link.yml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	text := fmt.Sprintf("base: %s\ntoken: %s\n", baseURL, relayToken)
	_ = os.WriteFile(path, []byte(text), 0o600)
}

func prepareConfigs(dir string) {
	_ = os.WriteFile(filepath.Join(dir, "server-icon.png"), serverIcon, 0o644)
	writeLink(dir)
	writeZoneConfig(dir)
	softenMobs(dir)
	path := filepath.Join(dir, "multipaper.yml")
	body, err := os.ReadFile(path)
	text := string(body)
	if err != nil {
		text = "optimizations:\n  ticks-per-inactive-entity-tracking: 20\npeer-connection:\n  compression-threshold: 256\n  consolidation-delay: 2\n"
	}
	text = replaceYAMLValue(text, "ticks-per-inactive-entity-tracking", "20")
	text = replaceYAMLValue(text, "consolidation-delay", "2")
	if !strings.Contains(text, "ticks-per-inactive-entity-tracking:") {
		text += "optimizations:\n  ticks-per-inactive-entity-tracking: 20\n"
	}
	_ = os.WriteFile(path, []byte(text), 0o644)
	paper := filepath.Join(dir, "config", "paper-global.yml")
	if body, err := os.ReadFile(paper); err == nil {
		text := string(body)
		text = strings.Replace(text, "gen-parallelism: default", "gen-parallelism: true", 1)
		text = strings.Replace(text, "gen-parallelism: 4", "gen-parallelism: true", 1)
		text = strings.Replace(text, "io-threads: -1", "io-threads: 2", 1)
		text = strings.Replace(text, "worker-threads: -1", "worker-threads: 4", 1)
		text = strings.Replace(text, "player-max-chunk-send-rate: 75.0", "player-max-chunk-send-rate: -1.0", 1)
		os.WriteFile(paper, []byte(text), 0o644)
	}
}

func ensureJava(dir string) (string, error) {
	name := "java"
	if runtime.GOOS == "windows" {
		name = "java.exe"
	}
	java := filepath.Join(dir, "runtime", "bin", name)
	if _, err := os.Stat(java); err == nil {
		return java, nil
	}
	if runtime.GOOS != "windows" {
		return "", fmt.Errorf("Java privé introuvable")
	}
	zipPath := filepath.Join(dir, "java.zip")
	if err := download(zipPath, "https://api.adoptium.net/v3/binary/latest/21/ga/windows/x64/jre/hotspot/normal/eclipse?project=jdk"); err != nil {
		return "", err
	}
	defer os.Remove(zipPath)
	tmp := filepath.Join(dir, "java-tmp")
	os.RemoveAll(tmp)
	if err := unzip(zipPath, tmp); err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	matches, _ := filepath.Glob(filepath.Join(tmp, "*", "bin", "java.exe"))
	if len(matches) == 0 {
		return "", fmt.Errorf("Java introuvable dans l'archive")
	}
	if err := os.Rename(filepath.Dir(filepath.Dir(matches[0])), filepath.Join(dir, "runtime")); err != nil {
		return "", err
	}
	return java, nil
}

func ensureFile(path, url string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	return download(path, url)
}

func download(path, url string) error {
	response, err := http.Get(url)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("téléchargement %s", response.Status)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = io.Copy(file, response.Body)
	return err
}

func unzip(src, dest string) error {
	reader, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer reader.Close()
	for _, file := range reader.File {
		target := filepath.Join(dest, file.Name)
		if !strings.HasPrefix(filepath.Clean(target), filepath.Clean(dest)+string(os.PathSeparator)) {
			return fmt.Errorf("chemin refusé")
		}
		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		in, err := file.Open()
		if err != nil {
			out.Close()
			return err
		}
		_, err = io.Copy(out, in)
		in.Close()
		out.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
