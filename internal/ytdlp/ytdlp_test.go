package ytdlp_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ytdl/internal/ratelimit"
	"ytdl/internal/ytdlp"
)

func fakeBin(t *testing.T) {
	t.Helper()
	t.Setenv("YTDLP_PATH", "../../testdata/fake-ytdlp.sh")
}

func TestGetMetadata_Video(t *testing.T) {
	fakeBin(t)
	items, err := ytdlp.GetMetadata("https://youtube.com/watch?v=dQw4w9WgXcQ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Title != "Never Gonna Give You Up" {
		t.Errorf("wrong title: %q", items[0].Title)
	}
	if items[0].Year != "1987" {
		t.Errorf("wrong year: %q", items[0].Year)
	}
}

func TestGetMetadata_Playlist(t *testing.T) {
	fakeBin(t)
	items, err := ytdlp.GetMetadata("https://youtube.com/playlist?list=PLabc123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("expected 3 items, got %d", len(items))
	}
}

func TestGetMetadata_RateLimit(t *testing.T) {
	fakeBin(t)
	_, err := ytdlp.GetMetadata("https://youtube.com/watch?v=429")
	if err == nil {
		t.Fatal("expected error")
	}
	if !ratelimit.IsRateLimit(err) {
		t.Errorf("expected rate limit error, got: %v", err)
	}
}

func TestSanitize(t *testing.T) {
	cases := []struct{ input, want string }{
		{"Normal Title", "Normal Title"},
		{"Title/With:Illegal*Chars", "TitleWithIllegalChars"},
		{"  spaces  ", "spaces"},
		{"multi   spaces", "multi spaces"},
		{"", "track"},
		{strings.Repeat("a", 150), strings.Repeat("a", 100)},
	}
	for _, c := range cases {
		if got := ytdlp.Sanitize(c.input); got != c.want {
			t.Errorf("Sanitize(%q) = %q, want %q", c.input, got, c.want)
		}
	}
}

// drainProgress lê o canal até receber o evento Done e retorna o percentual máximo visto.
func drainProgress(ch <-chan ytdlp.Progress) float64 {
	var maxPct float64
	for p := range ch {
		if p.Percent > maxPct {
			maxPct = p.Percent
		}
		if p.Done {
			break
		}
	}
	return maxPct
}

func TestDownload_CreatesFile(t *testing.T) {
	fakeBin(t)
	dir := t.TempDir()

	progress := make(chan ytdlp.Progress, 50)
	err := ytdlp.Download(ytdlp.DownloadOpts{
		URL:       "https://youtube.com/watch?v=dQw4w9WgXcQ",
		Title:     "Never Gonna Give You Up",
		Artist:    "Rick Astley",
		OutputDir: dir,
		Filename:  "Never Gonna Give You Up",
		Bitrate:   320,
	}, progress)
	drainProgress(progress)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := filepath.Join(dir, "Never Gonna Give You Up.mp3")
	if _, err := os.Stat(expected); os.IsNotExist(err) {
		t.Error("output file not created")
	}
}

func TestDownload_ReportsProgress(t *testing.T) {
	fakeBin(t)
	dir := t.TempDir()

	progress := make(chan ytdlp.Progress, 50)
	ytdlp.Download(ytdlp.DownloadOpts{
		URL: "https://youtube.com/watch?v=dQw4w9WgXcQ",
		OutputDir: dir, Filename: "track", Bitrate: 320,
	}, progress)

	maxPct := drainProgress(progress)
	if maxPct == 0 {
		t.Error("expected progress > 0")
	}
}
