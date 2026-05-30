package server

import (
	"net/http"

	"ytdl/internal/config"
	"ytdl/internal/handlers"
	"ytdl/internal/ratelimit"
)

func Start(addr string, cfg *config.Config) error {
	pools := ratelimit.NewPools(cfg.ConcurrencyMeta, cfg.ConcurrencyDownload)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", handlers.Health)
	mux.HandleFunc("GET /api/metadata", handlers.Metadata(pools.Meta, cfg.DelayMs))
	mux.HandleFunc("POST /api/download", handlers.Download(cfg))
	mux.HandleFunc("GET /api/library", handlers.Library)
	mux.HandleFunc("GET /api/tags", handlers.GetTags)
	mux.HandleFunc("PATCH /api/tags", handlers.PatchTags)
	mux.HandleFunc("GET /api/settings", handlers.GetSettings(cfg))
	mux.HandleFunc("PATCH /api/settings", handlers.PatchSettings(cfg, pools))

	mux.Handle("/", http.FileServer(http.Dir("frontend")))

	return http.ListenAndServe(addr, mux)
}
