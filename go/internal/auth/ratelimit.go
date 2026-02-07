package auth

import (
	"sync"
	"time"
)

type RateLimiter struct {
	limit   int
	window  time.Duration
	mu      sync.Mutex
	buckets map[string]*bucket
}

type bucket struct {
	count  int
	reset  time.Time
}

type RateLimitResult struct {
	Allowed   bool
	Limit     int
	Remaining int
	ResetAt   time.Time
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		limit:   limit,
		window:  window,
		buckets: make(map[string]*bucket),
	}
}

func (rl *RateLimiter) Allow(key string) RateLimitResult {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	b, ok := rl.buckets[key]
	if !ok || now.After(b.reset) {
		b = &bucket{
			count: 0,
			reset: now.Add(rl.window),
		}
		rl.buckets[key] = b
	}

	b.count++
	if b.count > rl.limit {
		return RateLimitResult{
			Allowed:   false,
			Limit:     rl.limit,
			Remaining: 0,
			ResetAt:   b.reset,
		}
	}

	return RateLimitResult{
		Allowed:   true,
		Limit:     rl.limit,
		Remaining: rl.limit - b.count,
		ResetAt:   b.reset,
	}
}
