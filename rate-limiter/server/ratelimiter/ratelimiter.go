package ratelimiter

type RateLimiter interface {
	Allow(key string) Result
}

type Result struct {
	Allowed bool
}
