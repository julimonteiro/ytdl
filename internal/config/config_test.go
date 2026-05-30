package config_test

import (
	"path/filepath"
	"testing"

	"ytdl/internal/config"
)

func TestLoad_DefaultsWhenFileNotFound(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "config.json")
	cfg, err := config.Load(tmp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.ConcurrencyMeta != 3 {
		t.Errorf("ConcurrencyMeta = %d, want 3", cfg.ConcurrencyMeta)
	}
	if cfg.ConcurrencyDownload != 5 {
		t.Errorf("ConcurrencyDownload = %d, want 5", cfg.ConcurrencyDownload)
	}
	if cfg.BitrateDefault != 320 {
		t.Errorf("BitrateDefault = %d, want 320", cfg.BitrateDefault)
	}
	if cfg.MaxRetries != 3 {
		t.Errorf("MaxRetries = %d, want 3", cfg.MaxRetries)
	}
	if cfg.NormalizeDefault != false {
		t.Errorf("NormalizeDefault = %v, want false", cfg.NormalizeDefault)
	}
}

func TestSaveAndLoad_RoundTrip(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "config.json")
	want := &config.Config{
		ConcurrencyMeta:     5,
		ConcurrencyDownload: 8,
		BitrateDefault:      192,
		NormalizeDefault:    true,
		DelayMs:             500,
		MaxRetries:          2,
	}
	if err := config.Save(tmp, want); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := config.Load(tmp)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if *got != *want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestValidate_ValidConfig(t *testing.T) {
	cfg := &config.Config{
		ConcurrencyMeta: 3, ConcurrencyDownload: 5,
		BitrateDefault: 320, DelayMs: 0, MaxRetries: 3,
	}
	if err := config.Validate(cfg); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestValidate_InvalidConcurrency(t *testing.T) {
	cases := []config.Config{
		{ConcurrencyMeta: 0, ConcurrencyDownload: 5, BitrateDefault: 320, MaxRetries: 3},
		{ConcurrencyMeta: 11, ConcurrencyDownload: 5, BitrateDefault: 320, MaxRetries: 3},
		{ConcurrencyMeta: 3, ConcurrencyDownload: 0, BitrateDefault: 320, MaxRetries: 3},
		{ConcurrencyMeta: 3, ConcurrencyDownload: 11, BitrateDefault: 320, MaxRetries: 3},
	}
	for _, c := range cases {
		cc := c
		if err := config.Validate(&cc); err == nil {
			t.Errorf("expected error for %+v", cc)
		}
	}
}

func TestValidate_InvalidBitrate(t *testing.T) {
	cfg := &config.Config{ConcurrencyMeta: 3, ConcurrencyDownload: 5, BitrateDefault: 256, MaxRetries: 3}
	if err := config.Validate(cfg); err == nil {
		t.Error("expected error for bitrate 256")
	}
}

func TestValidate_InvalidDelay(t *testing.T) {
	for _, delay := range []int{-1, 5001} {
		cfg := &config.Config{ConcurrencyMeta: 3, ConcurrencyDownload: 5, BitrateDefault: 320, DelayMs: delay, MaxRetries: 3}
		if err := config.Validate(cfg); err == nil {
			t.Errorf("expected error for delay %d", delay)
		}
	}
}

func TestValidate_InvalidRetries(t *testing.T) {
	for _, r := range []int{0, 6} {
		cfg := &config.Config{ConcurrencyMeta: 3, ConcurrencyDownload: 5, BitrateDefault: 320, MaxRetries: r}
		if err := config.Validate(cfg); err == nil {
			t.Errorf("expected error for retries %d", r)
		}
	}
}
