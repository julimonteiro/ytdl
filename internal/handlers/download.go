package handlers

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"ytdl/internal/config"
	"ytdl/internal/ratelimit"
	"ytdl/internal/ytdlp"
)

type downloadItem struct {
	ID           string `json:"id"`
	URL          string `json:"url"`
	Title        string `json:"title"`
	Artist       string `json:"artist"`
	Album        string `json:"album"`
	Year         string `json:"year"`
	Bitrate      int    `json:"bitrate"`
	Normalize    bool   `json:"normalize"`
	CoverBase64  string `json:"cover_base64"` // imagem custom do usuário (opcional)
}

func Download(cfg *config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Items []downloadItem `json:"items"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Items) == 0 {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming não suportado", http.StatusInternalServerError)
			return
		}

		var mu sync.Mutex
		sendEvent := func(event string, data any) {
			b, _ := json.Marshal(data)
			mu.Lock()
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b)
			flusher.Flush()
			mu.Unlock()
		}

		sem := make(chan struct{}, cfg.ConcurrencyDownload)
		var wg sync.WaitGroup

		for _, item := range req.Items {
			wg.Add(1)
			go func(item downloadItem) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

				bitrate := item.Bitrate
				if bitrate == 0 {
					bitrate = cfg.BitrateDefault
				}

				outputDir := buildOutputDir(item.Artist, item.Album)
				if err := os.MkdirAll(outputDir, 0755); err != nil {
					sendEvent("progress", map[string]any{"id": item.ID, "status": "error", "message": err.Error()})
					return
				}

				finalPath := filepath.Join(outputDir, ytdlp.Sanitize(item.Title)+".mp3")
				if _, err := os.Stat(finalPath); err == nil {
					sendEvent("progress", map[string]any{"id": item.ID, "status": "exists"})
					return
				}

				sendEvent("progress", map[string]any{"id": item.ID, "status": "downloading", "progress": 0})

				opts := ytdlp.DownloadOpts{
					URL:           item.URL,
					Title:         item.Title,
					Artist:        item.Artist,
					Album:         item.Album,
					Year:          item.Year,
					Bitrate:       bitrate,
					Normalize:     item.Normalize,
					OutputDir:     outputDir,
					Filename:      ytdlp.Sanitize(item.Title),
					SkipThumbnail: item.CoverBase64 != "", // pula thumbnail do YT se há cover custom
				}

				var err error
				delay := time.Second
				for attempt := 0; attempt < cfg.MaxRetries; attempt++ {
					if cfg.DelayMs > 0 {
						time.Sleep(time.Duration(cfg.DelayMs) * time.Millisecond)
					}

					ch := make(chan ytdlp.Progress, 30)
					go func() {
						for p := range ch {
							if !p.Done {
								sendEvent("progress", map[string]any{
									"id": item.ID, "status": "downloading", "progress": p.Percent,
								})
							}
						}
					}()
					err = ytdlp.Download(opts, ch)
					close(ch)

					if err == nil || !ratelimit.IsRateLimit(err) {
						break
					}
					if attempt < cfg.MaxRetries-1 {
						time.Sleep(delay)
						delay *= 2
					}
				}

				if err != nil {
					sendEvent("progress", map[string]any{"id": item.ID, "status": "error", "message": err.Error()})
					return
				}

				// Embute cover custom via ffmpeg (se fornecido)
				if item.CoverBase64 != "" {
					if embedErr := embedCustomCover(finalPath, item.CoverBase64); embedErr != nil {
						// Cover falhou mas MP3 existe — não é erro fatal
						_ = embedErr
					}
				}

				// Limpa .jpg residual do yt-dlp
				cleanupThumb(outputDir, ytdlp.Sanitize(item.Title))

				sendEvent("progress", map[string]any{"id": item.ID, "status": "done"})
			}(item)
		}

		wg.Wait()
		sendEvent("complete", map[string]any{"total": len(req.Items)})
	}
}

// embedCustomCover usa ffmpeg para substituir (ou adicionar) a capa do MP3.
func embedCustomCover(mp3Path, coverBase64 string) error {
	data, err := base64.StdEncoding.DecodeString(coverBase64)
	if err != nil {
		return err
	}

	tmp, err := os.CreateTemp("", "ytdl_cover_*.jpg")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	tmp.Close()

	outTmp := mp3Path + ".cover_tmp.mp3"
	cmd := exec.Command("ffmpeg",
		"-i", mp3Path,
		"-i", tmp.Name(),
		"-map", "0:a",
		"-map", "1:v",
		"-id3v2_version", "3",
		"-metadata:s:v", "title=Album cover",
		"-metadata:s:v", "comment=Cover (front)",
		"-c:a", "copy",
		"-loglevel", "error",
		"-y", outTmp,
	)
	if err := cmd.Run(); err != nil {
		os.Remove(outTmp)
		return err
	}
	return os.Rename(outTmp, mp3Path)
}

// cleanupThumb remove arquivos .jpg residuais que o yt-dlp deixa ao converter thumbnail.
func cleanupThumb(dir, baseName string) {
	for _, ext := range []string{".jpg", ".webp", ".png"} {
		os.Remove(filepath.Join(dir, baseName+ext))
	}
}

func buildOutputDir(artist, album string) string {
	base := "downloads"
	artist = ytdlp.Sanitize(artist)
	album = ytdlp.Sanitize(album)
	if artist == "" || artist == "track" {
		return base
	}
	if album == "" || album == "track" {
		return filepath.Join(base, artist)
	}
	return filepath.Join(base, artist, album)
}
