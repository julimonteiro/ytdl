package library_test

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"ytdl/internal/id3"
	"ytdl/internal/library"
)

func createMP3WithTags(t *testing.T, path string, tags id3.Tags) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	header := []byte{0x49, 0x44, 0x33, 0x03, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}
	if err := os.WriteFile(path, header, 0644); err != nil {
		t.Fatal(err)
	}
	if err := id3.WriteTags(path, tags); err != nil {
		t.Fatal(err)
	}
}

func TestScan_FindsAllMP3s(t *testing.T) {
	root := t.TempDir()

	createMP3WithTags(t, filepath.Join(root, "Artist A", "Album 1", "Track 1.mp3"),
		id3.Tags{Title: "Track 1", Artist: "Artist A", Album: "Album 1"})
	createMP3WithTags(t, filepath.Join(root, "Artist B", "Track 2.mp3"),
		id3.Tags{Title: "Track 2", Artist: "Artist B"})

	// Arquivo não-MP3 deve ser ignorado
	os.WriteFile(filepath.Join(root, "ignore.txt"), []byte("test"), 0644)

	tracks, err := library.Scan(root)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if len(tracks) != 2 {
		t.Fatalf("expected 2 tracks, got %d", len(tracks))
	}

	titles := []string{tracks[0].Title, tracks[1].Title}
	sort.Strings(titles)
	if titles[0] != "Track 1" || titles[1] != "Track 2" {
		t.Errorf("wrong titles: %v", titles)
	}
}

func TestScan_EmptyDir(t *testing.T) {
	root := t.TempDir()
	tracks, err := library.Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 0 {
		t.Errorf("expected 0 tracks, got %d", len(tracks))
	}
}

func TestScan_CorruptedFile(t *testing.T) {
	root := t.TempDir()

	// Arquivo corrompido
	os.WriteFile(filepath.Join(root, "corrupt.mp3"), []byte("not an mp3"), 0644)

	// Arquivo válido
	createMP3WithTags(t, filepath.Join(root, "valid.mp3"),
		id3.Tags{Title: "Valid Track"})

	tracks, err := library.Scan(root)
	if err != nil {
		t.Fatalf("Scan should not error on corrupted files: %v", err)
	}
	if len(tracks) != 2 {
		t.Errorf("expected 2 tracks (including corrupted), got %d", len(tracks))
	}
}

func TestScan_UsesFilenameAsTitleWhenTagEmpty(t *testing.T) {
	root := t.TempDir()
	createMP3WithTags(t, filepath.Join(root, "My Song.mp3"), id3.Tags{})

	tracks, err := library.Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 1 {
		t.Fatalf("expected 1 track, got %d", len(tracks))
	}
	if tracks[0].Title != "My Song" {
		t.Errorf("title = %q, want %q", tracks[0].Title, "My Song")
	}
}

func TestScan_ReturnsAccessiblePaths(t *testing.T) {
	root := t.TempDir()
	createMP3WithTags(t, filepath.Join(root, "sub", "track.mp3"), id3.Tags{Title: "Track"})

	tracks, err := library.Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(tracks) != 1 {
		t.Fatalf("expected 1 track")
	}
	if _, err := os.Stat(tracks[0].Path); err != nil {
		t.Errorf("path not accessible: %v", err)
	}
}
