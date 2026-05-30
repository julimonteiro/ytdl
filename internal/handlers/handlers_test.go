package handlers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ytdl/internal/config"
	"ytdl/internal/handlers"
	"ytdl/internal/ratelimit"
)

func fakeBin(t *testing.T) {
	t.Helper()
	t.Setenv("YTDLP_PATH", "../../testdata/fake-ytdlp.sh")
}

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/health", nil)
	w := httptest.NewRecorder()

	handlers.Health(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if _, ok := resp["ytdlp"]; !ok {
		t.Error("missing ytdlp field")
	}
	if _, ok := resp["ffmpeg"]; !ok {
		t.Error("missing ffmpeg field")
	}
}

func TestMetadataHandler_ValidURL(t *testing.T) {
	fakeBin(t)
	pool := ratelimit.NewPool(1)
	cfg := &config.Config{}

	req := httptest.NewRequest("GET", "/api/metadata?url=https://youtube.com/watch?v=dQw4w9WgXcQ", nil)
	w := httptest.NewRecorder()

	handlers.Metadata(pool, cfg.DelayMs)(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", w.Code, w.Body.String())
	}

	var resp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp["type"] != "video" {
		t.Errorf("type = %v, want video", resp["type"])
	}
	items, _ := resp["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
}

func TestMetadataHandler_MissingURL(t *testing.T) {
	pool := ratelimit.NewPool(1)
	req := httptest.NewRequest("GET", "/api/metadata", nil)
	w := httptest.NewRecorder()

	handlers.Metadata(pool, 0)(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", w.Code)
	}
}

func TestMetadataHandler_RateLimitError(t *testing.T) {
	fakeBin(t)
	pool := ratelimit.NewPool(1)
	req := httptest.NewRequest("GET", "/api/metadata?url=https://youtube.com/watch?v=429", nil)
	w := httptest.NewRecorder()

	handlers.Metadata(pool, 0)(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", w.Code)
	}
}

func TestTagsHandler_PathTraversal(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/tags?path=../../etc/passwd", nil)
	w := httptest.NewRecorder()

	handlers.GetTags(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", w.Code)
	}
}

func TestTagsHandler_GetAndPatch(t *testing.T) {
	dir := t.TempDir()
	mp3Path := filepath.Join(dir, "downloads", "test.mp3")
	os.MkdirAll(filepath.Dir(mp3Path), 0755)

	// Cria MP3 mínimo
	header := []byte{0x49, 0x44, 0x33, 0x03, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}
	os.WriteFile(mp3Path, header, 0644)

	// PATCH tags
	body := `{"path":"downloads/test.mp3","title":"Test","artist":"Artist","album":"Album","year":"2024"}`
	// Precisamos que o path seja relativo ao cwd — simula mudança de diretório
	origDir, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(origDir)

	req := httptest.NewRequest("PATCH", "/api/tags", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handlers.PatchTags(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("PATCH status = %d, want 204: %s", w.Code, w.Body.String())
	}

	// GET tags
	req2 := httptest.NewRequest("GET", "/api/tags?path=downloads/test.mp3", nil)
	w2 := httptest.NewRecorder()
	handlers.GetTags(w2, req2)

	if w2.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want 200", w2.Code)
	}
	var tags map[string]any
	json.Unmarshal(w2.Body.Bytes(), &tags)
	if tags["Title"] != "Test" {
		t.Errorf("Title = %v, want Test", tags["Title"])
	}
}

func TestSettingsHandler_GetReturnsDefaults(t *testing.T) {
	cfg := &config.Config{
		ConcurrencyMeta: 3, ConcurrencyDownload: 5,
		BitrateDefault: 320, MaxRetries: 3,
	}
	req := httptest.NewRequest("GET", "/api/settings", nil)
	w := httptest.NewRecorder()

	handlers.GetSettings(cfg)(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var resp config.Config
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.ConcurrencyDownload != 5 {
		t.Errorf("ConcurrencyDownload = %d, want 5", resp.ConcurrencyDownload)
	}
}
