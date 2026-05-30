.PHONY: install check run build test test-cover lint clean

## Instala todas as dependências do projeto (Go + ferramentas externas via brew)
install:
	@echo "→ Verificando Homebrew..."
	@which brew > /dev/null 2>&1 || (echo "Homebrew não encontrado. Instale em https://brew.sh" && exit 1)
	@echo "→ Instalando yt-dlp..."
	@brew install yt-dlp
	@echo "→ Instalando ffmpeg..."
	@brew install ffmpeg
	@echo "→ Baixando dependências Go..."
	@go mod download
	@echo ""
	@echo "✓ Tudo instalado. Rode: make run"

check:
	@which yt-dlp > /dev/null 2>&1 || (echo "yt-dlp não encontrado. Rode: make install" && exit 1)
	@which ffmpeg  > /dev/null 2>&1 || (echo "ffmpeg não encontrado. Rode: make install"  && exit 1)
	@which go      > /dev/null 2>&1 || (echo "Go não encontrado. Instale em https://go.dev/dl" && exit 1)
	@echo "✓ Dependências OK"

run: check
	go run main.go

build: check
	go build -o ytdl main.go

test:
	go test ./...

test-cover:
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out

lint:
	@which golangci-lint > /dev/null 2>&1 || brew install golangci-lint
	golangci-lint run ./...

clean:
	rm -f ytdl coverage.out
