package main

import (
	"archive/zip"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	masterAddress = "51.38.36.52:35353"
	relayAddress  = "51.38.36.52:35354"
	relayToken    = "1a4a50fd6f96fc85a7c12183d9ab8fa6"
	publicHost    = "51.38.36.52"
	workerJar     = "multipaper-1.20.1-52.jar"
)

func startWorker() error {
	dir, err := os.Executable()
	if err != nil {
		return err
	}
	dir = filepath.Dir(dir)
	if err := os.Chdir(dir); err != nil {
		return err
	}

	name, err := os.Hostname()
	if err != nil || name == "" {
		name = "worker"
	}
	port := portFor(name)

	java, err := ensureJava(dir)
	if err != nil {
		return err
	}
	if err := ensureFile(filepath.Join(dir, workerJar), "https://api.multipaper.io/v2/projects/multipaper/versions/1.20.1/builds/52/downloads/multipaper-1.20.1-52.jar"); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(dir, "plugins"), 0o755); err != nil {
		return err
	}
	if err := ensureFile(filepath.Join(dir, "plugins", "ViaVersion.jar"), "https://github.com/ViaVersion/ViaVersion/releases/download/5.12.2/ViaVersion-5.12.2.jar"); err != nil {
		return err
	}
	if err := ensureFile(filepath.Join(dir, "plugins", "ViaBackwards.jar"), "https://github.com/ViaVersion/ViaBackwards/releases/download/5.12.2/ViaBackwards-5.12.2.jar"); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "eula.txt"), []byte("eula=true\n"), 0o644); err != nil {
		return err
	}

	go func() {
		local := fmt.Sprintf("127.0.0.1:%d", port)
		for {
			if err := runAgent(relayAddress, relayToken, local, port); err != nil {
				log.Printf("relais: %v", err)
			}
			time.Sleep(2 * time.Second)
		}
	}()

	fmt.Printf("Worker %s vers %s\n", name, masterAddress)
	fmt.Printf("Dans Minecraft, rejoins localhost:%d\n", port)
	fmt.Println("Ferme cette fenetre pour arreter le worker.")
	fmt.Println()

	cmd := exec.Command(java,
		"-Xms1G", "-Xmx2G",
		"-DbungeecordName="+name,
		"-DmultipaperMasterAddress="+masterAddress,
		"-Dserver.address="+publicHost,
		"-Dproperties.online-mode=false",
		"-Dproperties.server-port="+fmt.Sprint(port),
		"-Dproperties.motd=Worker-"+name,
		"-Dproperties.view-distance=10",
		"-Dproperties.simulation-distance=6",
		"-jar", workerJar, "nogui",
	)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

func ensureJava(dir string) (string, error) {
	java := filepath.Join(dir, "runtime", "bin", "java.exe")
	if _, err := os.Stat(java); err == nil {
		return java, nil
	}
	log.Println("Telechargement de Java 21 pour ce worker...")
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
	matches, err := filepath.Glob(filepath.Join(tmp, "*", "bin", "java.exe"))
	if err != nil || len(matches) == 0 {
		return "", fmt.Errorf("Java introuvable dans l'archive")
	}
	root := filepath.Dir(filepath.Dir(matches[0]))
	if err := os.Rename(root, filepath.Join(dir, "runtime")); err != nil {
		return "", err
	}
	return java, nil
}

func ensureFile(path, url string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	log.Printf("Telechargement de %s...", filepath.Base(path))
	return download(path, url)
}

func download(path, url string) error {
	response, err := http.Get(url)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("telechargement %s: %s", url, response.Status)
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
			return fmt.Errorf("chemin refuse: %s", file.Name)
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
		out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, file.Mode())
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
