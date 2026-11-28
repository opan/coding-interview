package ratelimiter

import (
	"sync"
	"time"
)

type slidingWindowRateLimiter struct {
	limit    int
	window   time.Duration
	counters map[string]*windowPair
	mutex    sync.Mutex
}

type windowPair struct {
	currentCount int
	currentStart time.Time
	prevCount    int
	prevStart    time.Time
}

func NewSlidingWindowRateLimiter(limit int, window time.Duration) RateLimiter {
	return &slidingWindowRateLimiter{
		limit:    limit,
		window:   window,
		counters: make(map[string]*windowPair),
	}
}

func (rl *slidingWindowRateLimiter) Allow(key string) Result {
	rl.mutex.Lock()
	defer rl.mutex.Unlock()

	now := time.Now()
	currentWindowStart := now.Truncate(rl.window)

	wp, exists := rl.counters[key]

	if !exists {
		wp := &windowPair{currentStart: currentWindowStart}
		rl.counters[key] = wp
	}

	if currentWindowStart != wp.currentStart {
		wp.prevCount = 0

		if currentWindowStart.Sub(wp.currentStart) == rl.window {
			wp.prevCount = wp.currentCount
			wp.prevStart = wp.currentStart
		}

		wp.currentCount = 0
		wp.currentStart = currentWindowStart
	}

	return Result{Allowed: true}
}
