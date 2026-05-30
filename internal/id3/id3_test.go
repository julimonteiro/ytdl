package id3_test

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"ytdl/internal/id3"
)

// createMinimalMP3 gera um arquivo com header ID3v2.3 mínimo válido.
func createMinimalMP3(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	// ID3v2.3 header: "ID3" + version(3.0) + flags(0) + syncsafe size(0)
	header := []byte{0x49, 0x44, 0x33, 0x03, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}
	if err := os.WriteFile(path, header, 0644); err != nil {
		t.Fatal(err)
	}
}

// minimalJPEG retorna bytes de um JPEG 1x1 pixel mínimo válido.
func minimalJPEG() []byte {
	return []byte{
		0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 0x4A, 0x46, 0x49, 0x46, 0x00, 0x01,
		0x01, 0x00, 0x00, 0x01, 0x00, 0x01, 0x00, 0x00, 0xFF, 0xDB, 0x00, 0x43,
		0x00, 0x08, 0x06, 0x06, 0x07, 0x06, 0x05, 0x08, 0x07, 0x07, 0x07, 0x09,
		0x09, 0x08, 0x0A, 0x0C, 0x14, 0x0D, 0x0C, 0x0B, 0x0B, 0x0C, 0x19, 0x12,
		0x13, 0x0F, 0x14, 0x1D, 0x1A, 0x1F, 0x1E, 0x1D, 0x1A, 0x1C, 0x1C, 0x20,
		0x24, 0x2E, 0x27, 0x20, 0x22, 0x2C, 0x23, 0x1C, 0x1C, 0x28, 0x37, 0x29,
		0x2C, 0x30, 0x31, 0x34, 0x34, 0x34, 0x1F, 0x27, 0x39, 0x3D, 0x38, 0x32,
		0x3C, 0x2E, 0x33, 0x34, 0x32, 0xFF, 0xC0, 0x00, 0x0B, 0x08, 0x00, 0x01,
		0x00, 0x01, 0x01, 0x01, 0x11, 0x00, 0xFF, 0xC4, 0x00, 0x1F, 0x00, 0x00,
		0x01, 0x05, 0x01, 0x01, 0x01, 0x01, 0x01, 0x01, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08,
		0x09, 0x0A, 0x0B, 0xFF, 0xC4, 0x00, 0xB5, 0x10, 0x00, 0x02, 0x01, 0x03,
		0x03, 0x02, 0x04, 0x03, 0x05, 0x05, 0x04, 0x04, 0x00, 0x00, 0x01, 0x7D,
		0xFF, 0xDA, 0x00, 0x08, 0x01, 0x01, 0x00, 0x00, 0x3F, 0x00, 0xFB, 0xD2,
		0x8A, 0x28, 0x03, 0xFF, 0xD9,
	}
}

func TestWriteAndReadTags(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "test.mp3")
	createMinimalMP3(t, tmp)

	want := id3.Tags{Title: "Test Song", Artist: "Test Artist", Album: "Test Album", Year: "2024"}
	if err := id3.WriteTags(tmp, want); err != nil {
		t.Fatalf("WriteTags: %v", err)
	}

	got, err := id3.ReadTags(tmp)
	if err != nil {
		t.Fatalf("ReadTags: %v", err)
	}

	if got.Title != want.Title   { t.Errorf("title:  got %q, want %q", got.Title,  want.Title)  }
	if got.Artist != want.Artist { t.Errorf("artist: got %q, want %q", got.Artist, want.Artist) }
	if got.Album != want.Album   { t.Errorf("album:  got %q, want %q", got.Album,  want.Album)  }
	if got.Year != want.Year     { t.Errorf("year:   got %q, want %q", got.Year,   want.Year)   }
}

func TestWritePartialFields(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "test.mp3")
	createMinimalMP3(t, tmp)

	// Escreve todos os campos primeiro
	id3.WriteTags(tmp, id3.Tags{Title: "Original", Artist: "Original Artist"})

	// Sobrescreve apenas o artista
	if err := id3.WriteTags(tmp, id3.Tags{Artist: "New Artist"}); err != nil {
		t.Fatalf("WriteTags: %v", err)
	}

	got, err := id3.ReadTags(tmp)
	if err != nil {
		t.Fatalf("ReadTags: %v", err)
	}
	if got.Artist != "New Artist" {
		t.Errorf("artist = %q, want %q", got.Artist, "New Artist")
	}
}

func TestWriteAndReadThumbnail(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "test.mp3")
	createMinimalMP3(t, tmp)

	jpegData := minimalJPEG()
	b64 := base64.StdEncoding.EncodeToString(jpegData)

	if err := id3.WriteTags(tmp, id3.Tags{ThumbnailBase64: b64}); err != nil {
		t.Fatalf("WriteTags: %v", err)
	}

	got, err := id3.ReadTags(tmp)
	if err != nil {
		t.Fatalf("ReadTags: %v", err)
	}
	if !got.HasThumbnail {
		t.Error("expected HasThumbnail = true")
	}
	if got.ThumbnailBase64 != b64 {
		t.Error("thumbnail data mismatch")
	}
}

func TestReadTags_FileNotFound(t *testing.T) {
	_, err := id3.ReadTags("/nonexistent/path/test.mp3")
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}
