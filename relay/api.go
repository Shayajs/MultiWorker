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

const (
	apiVersion     = "0.8.5"
	updaterVersion = "0.8.1"
)

type changeNote struct {
	Version string `json:"version"`
	Text    string `json:"text"`
}

var changelog = []changeNote{
	{"0.8.5", "La mise a jour ferme Java s il est reste ouvert."},
	{"0.8.4", "Un etat recu n est plus renvoye. Les niveaux ne s annoncent plus en boucle."},
	{"0.8.2", "Le port du jeu n est plus garde par une ancienne fenetre Bedrock."},
	{"0.8.1", "Une seule fenetre. Le jeu s arrete proprement avant la copie. Update.exe se remplace seul. Ce journal."},
	{"0.8.0", "Mise a jour visible, avec la barre. Une adresse Java, et Autre IP."},
	{"0.7.3", "Les blocs proches arrivent tout de suite. Les blocs loin arrivent par lot."},
	{"0.7.2", "Java ici, Java a la maison, et Bedrock."},
	{"0.7.1", "Une animation au demarrage."},
	{"0.7.0", "Le terrain vient du serveur distant. Les blocs voyagent a part."},
	{"0.6.9", "Celui qui joue sur ce PC est administrateur de son serveur."},
	{"0.6.8", "L icone de la liste des serveurs est le logo MultiWorker."},
	{"0.6.7", "Une competence plus pauvre n ecrase plus la vraie. Maisons et metiers restent sur le serveur."},
	{"0.6.6", "Trois etapes pour jouer, une grande adresse, Demarrer et Eteindre."},
	{"0.6.5", "Les monstres ne sont plus recopies depuis le disque."},
	{"0.6.4", "Maisons, competences et metiers suivent le joueur."},
	{"0.6.3", "Un plantage de donnees de plugin ne ferme plus le serveur."},
	{"0.6.2", "Un nouveau plugin remplace l ancien. Ceux qui sortent de la liste partent."},
	{"0.6.1", "Le serveur survit a une donnee de plugin modifiee en meme temps."},
	{"0.6.0", "Slimefun demarre. La fenetre dit quand les bibliotheques se telechargent."},
	{"0.5.9", "Parametres : memoire, distance de rendu, distance de simulation."},
	{"0.5.8", "La fenetre montre qui est deja en jeu."},
	{"0.5.7", "La carte arrive fichier par fichier. La mise a jour attend un clic."},
	{"0.5.6", "La console Java reste cachee. Le journal reste dans la fenetre."},
	{"0.5.5", "Changer la seed remplace la carte, et son numero s affiche."},
	{"0.5.4", "Le vol est autorise. L apparition est en l air."},
	{"0.5.3", "Le logo entre dans la fenetre."},
	{"0.5.2", "On peut remplacer le programme, et changer la seed."},
	{"0.5.1", "Les plugins qui demandent une autre version de Minecraft sont retires."},
	{"0.5.0", "Comptes premium. Chunky et Harbor."},
	{"0.4.1", "Chaque plugin obligatoire est verifie. Le meme jar sur tous les PC."},
	{"0.4.0", "La carte et les plugins arrivent depuis le serveur, plusieurs fichiers a la fois."},
	{"0.3.0", "La fenetre : demarrer, eteindre, et le journal a cote."},
	{"0.2.0", "Le relais. Les PC s annoncent, et les chunks passent sans ouvrir la box."},
	{"0.1.0", "Plusieurs PC, le meme monde. Le jeu tourne chez le joueur. Le serveur distant garde la carte."},
}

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
	API            string         `json:"api"`
	WorkerVersion  string         `json:"workerVersion"`
	WorkerSHA256   string         `json:"workerSha256"`
	UpdaterVersion string         `json:"updaterVersion"`
	UpdaterSHA256  string         `json:"updaterSha256"`
	Changes        []changeNote   `json:"changes"`
	WorldSeed      string         `json:"worldSeed"`
	OnlineMode     bool           `json:"onlineMode"`
	Master         string         `json:"master"`
	Relay          string         `json:"relay"`
	Files          string         `json:"files"`
	Plugins        []pluginRule   `json:"plugins"`
	Workers        []workerReport `json:"workers"`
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
			API:            apiVersion,
			WorkerVersion:  apiVersion,
			WorkerSHA256:   fileSHA256(filepath.Join(baseDir, "MultiWorker.exe")),
			UpdaterVersion: updaterVersion,
			UpdaterSHA256:  fileSHA256(filepath.Join(baseDir, "Update.exe")),
			Changes:        changelog,
			WorldSeed:      readWorldSeed(filepath.Join(worldDir, "world", "level.dat")),
			OnlineMode:     true,
			Master:         "51.38.36.52:35353",
			Relay:          "51.38.36.52:35354",
			Files:          "http://51.38.36.52:8090",
			Plugins:        rules,
			Workers:        currentReports(),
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
