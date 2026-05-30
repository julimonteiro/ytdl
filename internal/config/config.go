package config

import (
	"encoding/json"
	"errors"
	"os"
)

type Config struct {
	ConcurrencyMeta     int  `json:"concurrency_meta"`
	ConcurrencyDownload int  `json:"concurrency_download"`
	BitrateDefault      int  `json:"bitrate_default"`
	NormalizeDefault    bool `json:"normalize_default"`
	DelayMs             int  `json:"delay_ms"`
	MaxRetries          int  `json:"max_retries"`
}

var defaults = Config{
	ConcurrencyMeta:     3,
	ConcurrencyDownload: 5,
	BitrateDefault:      320,
	NormalizeDefault:    false,
	DelayMs:             0,
	MaxRetries:          3,
}

func Load(path string) (*Config, error) {
	cfg := defaults
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return &cfg, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func Save(path string, cfg *Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func Validate(cfg *Config) error {
	if cfg.ConcurrencyMeta < 1 || cfg.ConcurrencyMeta > 10 {
		return errors.New("concurrency_meta deve ser entre 1 e 10")
	}
	if cfg.ConcurrencyDownload < 1 || cfg.ConcurrencyDownload > 10 {
		return errors.New("concurrency_download deve ser entre 1 e 10")
	}
	if cfg.BitrateDefault != 128 && cfg.BitrateDefault != 192 && cfg.BitrateDefault != 320 {
		return errors.New("bitrate_default deve ser 128, 192 ou 320")
	}
	if cfg.DelayMs < 0 || cfg.DelayMs > 5000 {
		return errors.New("delay_ms deve ser entre 0 e 5000")
	}
	if cfg.MaxRetries < 1 || cfg.MaxRetries > 5 {
		return errors.New("max_retries deve ser entre 1 e 5")
	}
	return nil
}
