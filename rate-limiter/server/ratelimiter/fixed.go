package ratelimiter

import (
	"sync"
	"time"
)

type counter struct {
	count       int
	windowStart time.Time
}

type fixedRateLimiter struct {
	requests map[string]*counter
	limit    int
	window   time.Duration
	mutex    sync.Mutex
}

func NewFixedRateLimiter(limit int, window time.Duration) RateLimiter {
	return &fixedRateLimiter{
		requests: make(map[string]*counter),
		limit:    limit,
		window:   window,
	}
}

func (rl *fixedRateLimiter) Allow(key string) Result {
	rl.mutex.Lock()
	defer rl.mutex.Unlock()

	now := time.Now()

	req, exists := rl.requests[key]

	if !exists || now.Sub(req.windowStart) >= rl.window {
		rl.requests[key] = &counter{windowStart: now}
	}

	/*
		// Alternatively we can use an exact clock boundaries e.g.: 12.00 to 12.01
		// above code start window is at the time of first request coming.

		currentWindow := now.Truncate(rl.window)

		if !currentWindow.Equal(rl.windowStart) {
			rl.windowStart = currentWindow
			rl.requests[key] = 0
		}
	*/

	if req.count > rl.limit {
		return Result{Allowed: false}
	}

	if req.count < rl.limit {
		rl.requests[key].count++
	}

	return Result{Allowed: true}
}

func (rl *fixedRateLimiter) resetCounter(key string) {
	time.Sleep(rl.window)
	rl.mutex.Lock()
	delete(rl.requests, key)
	rl.mutex.Unlock()
}
