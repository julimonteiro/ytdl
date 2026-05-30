package ytdlp

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

type Item struct {
	ID        string `json:"id"`
	URL       string `json:"webpage_url"`
	Title     string `json:"title"`
	Uploader  string `json:"uploader"`
	Album     string `json:"album"`
	Year      string
	Thumbnail string `json:"thumbnail"`
	Duration  int    `json:"duration"`
}

type DownloadOpts struct {
	URL          string
	Title        string
	Artist       string
	Album        string
	Year         string
	Bitrate      int
	Normalize    bool
	OutputDir    string
	Filename     string
	SkipThumbnail bool // não embute thumbnail do YouTube (usado quando cover custom é fornecido)
}

type Progress struct {
	Percent float64
	Done    bool
	Error   error
}

var progressRe = regexp.MustCompile(`(\d+(?:\.\d+)?)%`)

func bin() string {
	if p := os.Getenv("YTDLP_PATH"); p != "" {
		return p
	}
	return "yt-dlp"
}

// GetMetadata busca metadados de uma URL (vídeo ou playlist).
func GetMetadata(url string) ([]Item, error) {
	args := []string{"--dump-json", "--no-warnings", "--flat-playlist", url}
	out, err := exec.Command(bin(), args...).Output()
	if err != nil {
		return nil, parseError(err)
	}

	var items []Item
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		var raw map[string]any
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			continue
		}
		items = append(items, parseItem(raw))
	}
	return items, nil
}

func parseItem(raw map[string]any) Item {
	str := func(k string) string {
		v, _ := raw[k].(string)
		return v
	}
	dur := 0
	if v, ok := raw["duration"].(float64); ok {
		dur = int(v)
	}
	year := ""
	if d := str("upload_date"); len(d) >= 4 {
		year = d[:4]
	}
	url := str("webpage_url")
	if url == "" {
		url = str("url")
	}
	return Item{
		ID:        str("id"),
		URL:       url,
		Title:     str("title"),
		Uploader:  str("uploader"),
		Album:     str("album"),
		Year:      year,
		Thumbnail: str("thumbnail"),
		Duration:  dur,
	}
}

// Download baixa o áudio e converte para MP3, enviando progresso pelo canal.
func Download(opts DownloadOpts, progress chan<- Progress) error {
	outputPath := opts.OutputDir + "/" + opts.Filename + ".%(ext)s"

	args := []string{
		"-x", "--audio-format", "mp3",
		"--audio-quality", strconv.Itoa(bitrateToQuality(opts.Bitrate)),
		"--no-playlist", "--no-warnings",
		"-o", outputPath,
		"--add-metadata",
	}
	if !opts.SkipThumbnail {
		args = append(args, "--embed-thumbnail", "--convert-thumbnails", "jpg")
	}

	var meta []string
	if opts.Title != "" {
		meta = append(meta, fmt.Sprintf(`-metadata title="%s"`, escape(opts.Title)))
	}
	if opts.Artist != "" {
		meta = append(meta, fmt.Sprintf(`-metadata artist="%s"`, escape(opts.Artist)))
	}
	if opts.Album != "" {
		meta = append(meta, fmt.Sprintf(`-metadata album="%s"`, escape(opts.Album)))
	}
	if opts.Year != "" {
		meta = append(meta, fmt.Sprintf(`-metadata date="%s"`, escape(opts.Year)))
	}
	if len(meta) > 0 {
		args = append(args, "--ppa", "ffmpeg:"+strings.Join(meta, " "))
	}

	if opts.Normalize {
		args = append(args, "--ppa", "ffmpeg:-af loudnorm=I=-16:TP=-1.5:LRA=11")
	}

	args = append(args, opts.URL)

	cmd := exec.Command(bin(), args...)
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		return err
	}

	var (
		wg          sync.WaitGroup
		stderrBuf   strings.Builder
	)
	wg.Add(1)
	go func() {
		defer wg.Done()
		buf := make([]byte, 512)
		for {
			n, readErr := stderr.Read(buf)
			if n > 0 {
				chunk := buf[:n]
				stderrBuf.Write(chunk)
				if m := progressRe.FindSubmatch(chunk); m != nil {
					pct, _ := strconv.ParseFloat(string(m[1]), 64)
					progress <- Progress{Percent: pct}
				}
			}
			if readErr != nil {
				break
			}
		}
	}()

	cmdErr := cmd.Wait()
	wg.Wait()

	if cmdErr != nil {
		// Se o arquivo MP3 já existe, o áudio foi baixado — só o pós-processamento falhou
		expectedPath := opts.OutputDir + "/" + opts.Filename + ".mp3"
		if _, statErr := os.Stat(expectedPath); statErr == nil {
			progress <- Progress{Done: true}
			return nil
		}
		stderr := strings.TrimSpace(stderrBuf.String())
		err := fmt.Errorf("%s", lastLine(stderr))
		progress <- Progress{Done: true, Error: err}
		return err
	}
	progress <- Progress{Done: true}
	return nil
}

// Sanitize remove caracteres inválidos para nomes de arquivo/pasta.
func Sanitize(s string) string {
	re := regexp.MustCompile(`[\\/:*?"<>|]`)
	s = re.ReplaceAllString(s, "")
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 100 {
		s = s[:100]
	}
	if s == "" {
		return "track"
	}
	return s
}

// isPostProcessError detecta falhas em pós-processamento (thumbnail/metadata)
// onde o arquivo de áudio já foi criado com sucesso.
func isPostProcessError(stderr string) bool {
	postProc := []string{"EmbedThumbnail", "ThumbnailsConvertor", "FFmpegMetadataPP", "AtomicParsley"}
	for _, pp := range postProc {
		if strings.Contains(stderr, pp) {
			return true
		}
	}
	return false
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if l := strings.TrimSpace(lines[i]); l != "" {
			return l
		}
	}
	return s
}

func bitrateToQuality(kbps int) int {
	switch kbps {
	case 128:
		return 6
	case 192:
		return 4
	default:
		return 0
	}
}

func escape(s string) string {
	return strings.ReplaceAll(s, `"`, `\"`)
}

func parseError(err error) error {
	if exitErr, ok := err.(*exec.ExitError); ok {
		stderr := string(exitErr.Stderr)
		if strings.Contains(stderr, "429") || strings.Contains(stderr, "Too Many Requests") {
			return fmt.Errorf("rate_limit: %s", strings.TrimSpace(stderr))
		}
		return fmt.Errorf("yt-dlp: %s", strings.TrimSpace(stderr))
	}
	return err
}
