package id3

import (
	"encoding/base64"
	"fmt"

	"github.com/bogem/id3v2/v2"
)

type Tags struct {
	Title           string
	Artist          string
	Album           string
	Year            string
	ThumbnailBase64 string
	HasThumbnail    bool
}

// ReadTags lê as tags ID3v2 de um arquivo MP3.
func ReadTags(path string) (Tags, error) {
	tag, err := id3v2.Open(path, id3v2.Options{Parse: true})
	if err != nil {
		return Tags{}, err
	}
	defer tag.Close()

	t := Tags{
		Title:  tag.Title(),
		Artist: tag.Artist(),
		Album:  tag.Album(),
		Year:   tag.Year(),
	}

	pics := tag.GetFrames(tag.CommonID("Attached picture"))
	if len(pics) > 0 {
		if pic, ok := pics[0].(id3v2.PictureFrame); ok && len(pic.Picture) > 0 {
			t.ThumbnailBase64 = base64.StdEncoding.EncodeToString(pic.Picture)
			t.HasThumbnail = true
		}
	}

	return t, nil
}

// WriteTags escreve as tags ID3v2 em um arquivo MP3 existente.
// Apenas campos não-vazios são sobrescritos.
func WriteTags(path string, t Tags) error {
	tag, err := id3v2.Open(path, id3v2.Options{Parse: true})
	if err != nil {
		return err
	}
	defer tag.Close()

	if t.Title != "" {
		tag.SetTitle(t.Title)
	}
	if t.Artist != "" {
		tag.SetArtist(t.Artist)
	}
	if t.Album != "" {
		tag.SetAlbum(t.Album)
	}
	if t.Year != "" {
		tag.SetYear(t.Year)
	}

	if t.ThumbnailBase64 != "" {
		imgData, err := base64.StdEncoding.DecodeString(t.ThumbnailBase64)
		if err != nil {
			return fmt.Errorf("thumbnail inválida: %w", err)
		}
		tag.DeleteFrames(tag.CommonID("Attached picture"))
		tag.AddAttachedPicture(id3v2.PictureFrame{
			Encoding:    id3v2.EncodingUTF8,
			MimeType:    detectMime(imgData),
			PictureType: id3v2.PTFrontCover,
			Description: "Cover",
			Picture:     imgData,
		})
	}

	return tag.Save()
}

func detectMime(data []byte) string {
	if len(data) >= 4 && data[0] == 0x89 && data[1] == 0x50 {
		return "image/png"
	}
	return "image/jpeg"
}
