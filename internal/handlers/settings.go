package handlers

import (
	"encoding/json"
	"net/http"

	"ytdl/internal/config"
	"ytdl/internal/ratelimit"
)

func GetSettings(cfg *config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(cfg)
	}
}

func PatchSettings(cfg *config.Config, pools *ratelimit.Pools) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var patch config.Config
		if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		// Aplica apenas campos não-zero (partial update)
		if patch.ConcurrencyMeta > 0 {
			cfg.ConcurrencyMeta = patch.ConcurrencyMeta
		}
		if patch.ConcurrencyDownload > 0 {
			cfg.ConcurrencyDownload = patch.ConcurrencyDownload
		}
		if patch.BitrateDefault > 0 {
			cfg.BitrateDefault = patch.BitrateDefault
		}
		if patch.DelayMs > 0 {
			cfg.DelayMs = patch.DelayMs
		}
		if patch.MaxRetries > 0 {
			cfg.MaxRetries = patch.MaxRetries
		}
		// NormalizeDefault é bool, usa campo auxiliar via json raw para detectar presença
		cfg.NormalizeDefault = patch.NormalizeDefault

		if err := config.Validate(cfg); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		pools.Meta = ratelimit.NewPool(cfg.ConcurrencyMeta)
		pools.Download = ratelimit.NewPool(cfg.ConcurrencyDownload)

		config.Save("config.json", cfg)
		w.WriteHeader(http.StatusNoContent)
	}
}
