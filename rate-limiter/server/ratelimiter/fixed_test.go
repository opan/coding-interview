package ratelimiter_test

import (
	"testing"
	"time"

	ratelimiter "github.com/coding-interview/rate-limiter/server/ratelimiter"
)

func TestFixedRateLimiter(t *testing.T) {
	limiter := ratelimiter.NewFixedRateLimiter(2, 4*time.Second)

	// First two requests should be allowed
	if !limiter.Allow("user1").Allowed {
		t.Error("Expected first request to be allowed")
	}
	if !limiter.Allow("user1").Allowed {
		t.Error("Expected second request to be allowed")
	}

	// Third request should be denied
	if !limiter.Allow("user1").Allowed {
		t.Error("Expected third request to be denied")
	}

}
