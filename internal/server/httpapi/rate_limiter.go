package httpapi

import (
	"sync"
	"time"
)

type ipRateLimiter struct {
	limit   int
	mu      sync.Mutex
	buckets map[string]rateBucket
}

type rateBucket struct {
	windowStart int64
	count       int
}

func newIPRateLimiter(limit int) *ipRateLimiter {
	if limit <= 0 {
		return nil
	}
	return &ipRateLimiter{
		limit:   limit,
		buckets: make(map[string]rateBucket),
	}
}

func (l *ipRateLimiter) Allow(ip string, now time.Time) bool {
	if l == nil || l.limit <= 0 {
		return true
	}
	if ip == "" {
		ip = "unknown"
	}

	window := now.UTC().Unix() / 60
	l.mu.Lock()
	defer l.mu.Unlock()

	b := l.buckets[ip]
	if b.windowStart != window {
		b.windowStart = window
		b.count = 0
	}
	if b.count >= l.limit {
		l.buckets[ip] = b
		return false
	}
	b.count++
	l.buckets[ip] = b
	return true
}
