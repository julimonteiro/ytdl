package handlers

import (
	"encoding/json"
	"net/http"
	"os/exec"
	"strings"
)

func Health(w http.ResponseWriter, r *http.Request) {
	_, ytdlpErr := exec.LookPath("yt-dlp")
	_, ffmpegErr := exec.LookPath("ffmpeg")

	var version string
	if out, err := exec.Command("yt-dlp", "--version").Output(); err == nil {
		version = strings.TrimSpace(string(out))
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"ytdlp":        ytdlpErr == nil,
		"ytdlpVersion": version,
		"ffmpeg":       ffmpegErr == nil,
	})
}
