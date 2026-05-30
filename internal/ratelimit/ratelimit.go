package ratelimit

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Pool limita quantas operações correm ao mesmo tempo via semáforo.
type Pool struct {
	sem chan struct{}
}

func NewPool(n int) *Pool {
	return &Pool{sem: make(chan struct{}, n)}
}

// Do adquire um slot, executa fn e libera. Respeita cancelamento de contexto.
func (p *Pool) Do(ctx context.Context, fn func() error) error {
	select {
	case p.sem <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-p.sem }()
	return fn()
}

// Pools agrupa os dois pools usados pelo servidor.
type Pools struct {
	Meta     *Pool
	Download *Pool
}

func NewPools(concMeta, concDownload int) *Pools {
	return &Pools{
		Meta:     NewPool(concMeta),
		Download: NewPool(concDownload),
	}
}

// WithDelay envolve fn adicionando um sleep antes de executar.
func WithDelay(delayMs int, fn func() error) func() error {
	return func() error {
		if delayMs > 0 {
			time.Sleep(time.Duration(delayMs) * time.Millisecond)
		}
		return fn()
	}
}

// IsRateLimit detecta erros de rate limit no output do yt-dlp.
func IsRateLimit(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "rate_limit") ||
		strings.Contains(msg, "429") ||
		strings.Contains(msg, "Too Many Requests")
}

// WithRetry executa fn até maxAttempts vezes com backoff exponencial.
// Só faz retry em erros de rate limit — outros erros retornam imediatamente.
func WithRetry(maxAttempts int, fn func() error) error {
	var lastErr error
	delay := time.Second

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		lastErr = fn()
		if lastErr == nil {
			return nil
		}
		if !IsRateLimit(lastErr) {
			return lastErr
		}
		if attempt < maxAttempts {
			time.Sleep(delay)
			delay *= 2
		}
	}
	return fmt.Errorf("falhou após %d tentativas: %w", maxAttempts, lastErr)
}
