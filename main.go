package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"

	"ytdl/internal/config"
	"ytdl/internal/server"
)

func main() {
	if err := checkDeps(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	cfg, err := config.Load("config.json")
	if err != nil {
		log.Fatalf("erro ao carregar config: %v", err)
	}

	addr := ":47891"
	fmt.Printf("\n🎵 ytdl rodando em http://localhost%s\n\n", addr)
	go openBrowser("http://localhost" + addr)

	if err := server.Start(addr, cfg); err != nil {
		log.Fatal(err)
	}
}

func checkDeps() error {
	for _, dep := range []string{"yt-dlp", "ffmpeg"} {
		if _, err := exec.LookPath(dep); err != nil {
			return fmt.Errorf("dependência não encontrada: %s\n  macOS: brew install %s", dep, dep)
		}
	}
	return nil
}

func openBrowser(url string) {
	for _, cmd := range []string{"open", "xdg-open", "start"} {
		if _, err := exec.LookPath(cmd); err == nil {
			exec.Command(cmd, url).Start()
			return
		}
	}
}
