package library

import (
	"io/fs"
	"path/filepath"
	"strings"

	"ytdl/internal/id3"
)

type Track struct {
	Path         string `json:"path"`
	Title        string `json:"title"`
	Artist       string `json:"artist"`
	Album        string `json:"album"`
	Year         string `json:"year"`
	HasThumbnail bool   `json:"has_thumbnail"`
}

// Scan percorre root recursivamente e retorna todas as faixas MP3 encontradas.
func Scan(root string) ([]Track, error) {
	var tracks []Track

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // ignora erros em entradas individuais
		}
		if d.IsDir() || !strings.HasSuffix(strings.ToLower(path), ".mp3") {
			return nil
		}

		tags, readErr := id3.ReadTags(path)
		if readErr != nil {
			tags = id3.Tags{}
		}

		title := tags.Title
		if title == "" {
			title = strings.TrimSuffix(filepath.Base(path), ".mp3")
		}

		tracks = append(tracks, Track{
			Path:         path,
			Title:        title,
			Artist:       tags.Artist,
			Album:        tags.Album,
			Year:         tags.Year,
			HasThumbnail: tags.HasThumbnail,
		})
		return nil
	})

	return tracks, err
}
