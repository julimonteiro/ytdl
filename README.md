# ytdl — YouTube to MP3

Baixe músicas do YouTube como MP3 com metadados completos, direto do navegador. Interface escura estilo YouTube, downloads paralelos e biblioteca local com edição de tags ID3.

## Requisitos

- **Go** 1.22+ — https://go.dev/dl
- **yt-dlp** e **ffmpeg** — instalados via `make install`

## Instalação

```bash
make install   # instala yt-dlp e ffmpeg via Homebrew + baixa dependências Go
make run       # compila e abre no navegador (http://localhost:47891)
```

## Funcionalidades

**Download**
- Adiciona URLs do YouTube uma a uma ou busca por nome
- Edita metadados (título, artista, álbum, ano, bitrate, normalização) antes de baixar
- Seleção múltipla com toolbar de batch — aplica artista, álbum, ano, bitrate e capa a todas de uma vez
- Importa metadados de uma faixa já existente na biblioteca, escolhendo campo a campo quais copiar
- Capa personalizada por faixa — clica na thumbnail para trocar antes de baixar
- Progresso individual em tempo real via SSE
- Downloads paralelos configuráveis

**Biblioteca**
- Escaneia automaticamente a pasta `downloads/` e lê as tags ID3
- Filtro por título, artista ou álbum
- Editor de tags inline (título, artista, álbum, ano, capa)

**Configurações**
- Concurrency de downloads e de buscas de metadados
- Bitrate padrão (128 / 192 / 320 kbps)
- Normalização de volume EBU R128 por padrão
- Delay entre requests e máximo de retries (para rate limit)

## Estrutura de pastas

Os MP3s são salvos em:

```
downloads/
└── Artista/
    └── Álbum/
        └── Título.mp3
```

## Estrutura do projeto

```
ytdl/
├── main.go                  ← ponto de entrada, verificação de deps, abre browser
├── frontend/
│   └── index.html           ← UI completa (CSS + JS inline, sem build step)
├── internal/
│   ├── config/              ← leitura/escrita de config.json
│   ├── handlers/            ← HTTP handlers (download, metadata, library, tags, settings)
│   ├── id3/                 ← leitura e escrita de tags ID3 via bogem/id3v2
│   ├── library/             ← scan recursivo de downloads/
│   ├── ratelimit/           ← semaphore pool + backoff exponencial
│   ├── server/              ← registro de rotas
│   └── ytdlp/               ← wrapper do yt-dlp (metadata + download + progresso)
├── testdata/
│   └── fake-ytdlp.sh        ← mock do yt-dlp para testes
└── Makefile
```

## Comandos

```bash
make install     # instala dependências (yt-dlp, ffmpeg, go modules)
make run         # roda o servidor
make build       # gera o binário ./ytdl
make test        # roda todos os testes
make test-cover  # testes com cobertura (abre HTML)
make lint        # golangci-lint
make clean       # remove binário e coverage
```
