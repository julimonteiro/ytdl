#!/bin/bash
# Mock do yt-dlp para testes — sem acesso à rede
# Usa "$@" com quoting correto para lidar com paths com espaços

# --version
for arg in "$@"; do
  if [ "$arg" = "--version" ]; then
    echo "2026.03.17"
    exit 0
  fi
done

# Rate limit simulado: URL contém "429"
for arg in "$@"; do
  case "$arg" in
    *429*) echo "[download] HTTP Error 429: Too Many Requests" >&2; exit 1 ;;
  esac
done

# Playlist: URL contém "list="
for arg in "$@"; do
  case "$arg" in
    *list=*)
      echo '{"id":"aaa","title":"Track 1","uploader":"Artist A","album":"","duration":180,"upload_date":"20230101","view_count":1000,"thumbnail":"https://example.com/1.jpg","webpage_url":"https://youtube.com/watch?v=aaa","tags":[]}'
      echo '{"id":"bbb","title":"Track 2","uploader":"Artist B","album":"","duration":200,"upload_date":"20230201","view_count":2000,"thumbnail":"https://example.com/2.jpg","webpage_url":"https://youtube.com/watch?v=bbb","tags":[]}'
      echo '{"id":"ccc","title":"Track 3","uploader":"Artist C","album":"","duration":220,"upload_date":"20230301","view_count":3000,"thumbnail":"https://example.com/3.jpg","webpage_url":"https://youtube.com/watch?v=ccc","tags":[]}'
      exit 0
      ;;
  esac
done

# --dump-json: vídeo único
for arg in "$@"; do
  if [ "$arg" = "--dump-json" ]; then
    echo '{"id":"dQw4w9WgXcQ","title":"Never Gonna Give You Up","uploader":"Rick Astley","album":"","duration":213,"upload_date":"19871027","view_count":1400000000,"thumbnail":"https://i.ytimg.com/vi/dQw4w9WgXcQ/maxresdefault.jpg","webpage_url":"https://www.youtube.com/watch?v=dQw4w9WgXcQ","tags":[]}'
    exit 0
  fi
done

# Download: flag -x presente — cria arquivo de saída e emite progresso no stderr
HAS_X=0
OUTPUT=""
PREV=""
for arg in "$@"; do
  if [ "$PREV" = "-o" ]; then
    # Substitui .%(ext)s por .mp3
    OUTPUT="${arg/.%(ext)s/.mp3}"
  fi
  if [ "$arg" = "-x" ]; then
    HAS_X=1
  fi
  PREV="$arg"
done

if [ "$HAS_X" = "1" ]; then
  if [ -n "$OUTPUT" ]; then
    mkdir -p "$(dirname "$OUTPUT")" 2>/dev/null
    touch "$OUTPUT"
  fi
  # Progresso no stderr (como o yt-dlp real faz)
  echo "[download]   0.0% of 5.00MiB at  1.00MiB/s ETA 00:05" >&2
  echo "[download]  50.0% of 5.00MiB at  2.00MiB/s ETA 00:02" >&2
  echo "[download] 100.0% of 5.00MiB at  3.00MiB/s ETA 00:00" >&2
  exit 0
fi

echo "fake-ytdlp: args não reconhecidos: $*" >&2
exit 1
