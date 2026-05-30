package ratelimit_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"ytdl/internal/ratelimit"
)

func TestPool_LimitsConcurrency(t *testing.T) {
	pool := ratelimit.NewPool(2)
	var mu sync.Mutex
	current, maxSeen := 0, 0

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			pool.Do(context.Background(), func() error {
				mu.Lock()
				current++
				if current > maxSeen {
					maxSeen = current
				}
				mu.Unlock()
				time.Sleep(10 * time.Millisecond)
				mu.Lock()
				current--
				mu.Unlock()
				return nil
			})
		}()
	}
	wg.Wait()
	if maxSeen > 2 {
		t.Errorf("max concurrent = %d, want <= 2", maxSeen)
	}
}

func TestPool_RespectsContextCancellation(t *testing.T) {
	pool := ratelimit.NewPool(1)
	// Ocupa o único slot
	pool.Do(context.Background(), func() error {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
		defer cancel()
		err := pool.Do(ctx, func() error { return nil })
		if err == nil {
			t.Error("expected context error")
		}
		return nil
	})
}

func TestWithRetry_SucceedsFirstTry(t *testing.T) {
	calls := 0
	err := ratelimit.WithRetry(3, func() error {
		calls++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Errorf("expected 1 call, got %d", calls)
	}
}

func TestWithRetry_RetriesOnRateLimit(t *testing.T) {
	calls := 0
	err := ratelimit.WithRetry(3, func() error {
		calls++
		if calls < 3 {
			return fmt.Errorf("rate_limit: HTTP 429")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 3 {
		t.Errorf("expected 3 calls, got %d", calls)
	}
}

func TestWithRetry_DoesNotRetryNonRateLimit(t *testing.T) {
	calls := 0
	err := ratelimit.WithRetry(3, func() error {
		calls++
		return fmt.Errorf("network unreachable")
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if calls != 1 {
		t.Errorf("expected 1 call, got %d", calls)
	}
}

func TestWithRetry_ExhaustsAttempts(t *testing.T) {
	err := ratelimit.WithRetry(2, func() error {
		return fmt.Errorf("rate_limit: 429")
	})
	if err == nil {
		t.Fatal("expected error after exhausting retries")
	}
}

func TestIsRateLimit(t *testing.T) {
	cases := []struct {
		msg  string
		want bool
	}{
		{"rate_limit: something", true},
		{"HTTP 429 Too Many Requests", true},
		{"Too Many Requests from server", true},
		{"network unreachable", false},
		{"file not found", false},
		{"", false},
	}
	for _, c := range cases {
		err := fmt.Errorf("%s", c.msg)
		if c.msg == "" {
			if got := ratelimit.IsRateLimit(nil); got != false {
				t.Error("IsRateLimit(nil) should be false")
			}
			continue
		}
		if got := ratelimit.IsRateLimit(err); got != c.want {
			t.Errorf("IsRateLimit(%q) = %v, want %v", c.msg, got, c.want)
		}
	}
}

func TestWithDelay_AppliesDelay(t *testing.T) {
	delay := 50
	start := time.Now()
	ratelimit.WithDelay(delay, func() error { return nil })()
	elapsed := time.Since(start)
	if elapsed < time.Duration(delay)*time.Millisecond {
		t.Errorf("delay too short: %v < %dms", elapsed, delay)
	}
}

func TestWithDelay_ZeroDelayNoSleep(t *testing.T) {
	start := time.Now()
	ratelimit.WithDelay(0, func() error { return nil })()
	if time.Since(start) > 10*time.Millisecond {
		t.Error("zero delay should not sleep")
	}
}
