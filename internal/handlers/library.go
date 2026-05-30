package handlers

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"ytdl/internal/id3"
	"ytdl/internal/library"
)

func Library(w http.ResponseWriter, r *http.Request) {
	tracks, err := library.Scan("downloads")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if tracks == nil {
		tracks = []library.Track{}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tracks)
}

func GetTags(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	if !isValidPath(path) {
		http.Error(w, "path inválido", http.StatusBadRequest)
		return
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		http.Error(w, "arquivo não encontrado", http.StatusNotFound)
		return
	}

	tags, err := id3.ReadTags(path)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tags)
}

func PatchTags(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path            string `json:"path"`
		Title           string `json:"title"`
		Artist          string `json:"artist"`
		Album           string `json:"album"`
		Year            string `json:"year"`
		ThumbnailBase64 string `json:"thumbnail_base64"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if !isValidPath(req.Path) {
		http.Error(w, "path inválido", http.StatusBadRequest)
		return
	}

	err := id3.WriteTags(req.Path, id3.Tags{
		Title:           req.Title,
		Artist:          req.Artist,
		Album:           req.Album,
		Year:            req.Year,
		ThumbnailBase64: req.ThumbnailBase64,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func isValidPath(p string) bool {
	if p == "" {
		return false
	}
	clean := filepath.Clean(p)
	sep := string(filepath.Separator)
	return strings.HasPrefix(clean, "downloads"+sep) || clean == "downloads"
}
