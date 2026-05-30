package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"ytdl/internal/ratelimit"
	"ytdl/internal/ytdlp"
)

func Metadata(pool *ratelimit.Pool, delayMs int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		url := r.URL.Query().Get("url")
		if url == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "url obrigatória"})
			return
		}

		// Busca por nome: converte texto puro em pesquisa yt-dlp
		if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
			url = "ytsearch5:" + url
		}

		var items []ytdlp.Item
		err := pool.Do(r.Context(), ratelimit.WithDelay(delayMs, func() error {
			var e error
			items, e = ytdlp.GetMetadata(url)
			return e
		}))
		if err != nil {
			if err == context.Canceled || err == context.DeadlineExceeded {
				return
			}
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}

		responseType := "video"
		if len(items) > 1 {
			responseType = "playlist"
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"type":  responseType,
			"items": items,
		})
	}
}
