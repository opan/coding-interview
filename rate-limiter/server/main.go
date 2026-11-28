package main

import (
	"log"
	"os"
	"time"

	ratelimiter "github.com/coding-interview/rate-limiter/server/ratelimiter"
)

func main() {
	rateLimiterType := os.Getenv("RATE_LIMITER_TYPE")
	var limiter ratelimiter.RateLimiter

	switch rateLimiterType {
	case "fixed":
		limiter = ratelimiter.NewFixedRateLimiter(5, 1*time.Minute)
		// Use the limiter as needed
	default:
		panic("Unsupported rate limiter type")
	}

	result := limiter.Allow("user123")

	if result.Allowed {
		log.Println("Request allowed")
	} else {
		log.Println("Request denied")
	}
}
