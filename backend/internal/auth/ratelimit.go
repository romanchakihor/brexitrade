package auth

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type attemptEntry struct {
	failures     []time.Time
	blockedUntil time.Time
}

// LoginRateLimiter enforces brute-force lockout per IP address.
type LoginRateLimiter struct {
	mu          sync.Mutex
	maxAttempts int
	window      time.Duration
	lockout     time.Duration
	entries     map[string]*attemptEntry
}

func NewLoginRateLimiter(maxAttempts int, window, lockout time.Duration) *LoginRateLimiter {
	return &LoginRateLimiter{
		maxAttempts: maxAttempts,
		window:      window,
		lockout:     lockout,
		entries:     make(map[string]*attemptEntry),
	}
}

func (l *LoginRateLimiter) CheckBlocked(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	e, ok := l.entries[key]
	if !ok {
		return false, 0
	}
	if now.Before(e.blockedUntil) {
		return true, e.blockedUntil.Sub(now)
	}
	return false, 0
}

func (l *LoginRateLimiter) RecordFailure(key string) (attemptsLeft int, blockedFor time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	e, ok := l.entries[key]
	if !ok {
		e = &attemptEntry{}
		l.entries[key] = e
	}

	if now.Before(e.blockedUntil) {
		return 0, e.blockedUntil.Sub(now)
	}

	cutoff := now.Add(-l.window)
	valid := make([]time.Time, 0, len(e.failures)+1)
	for _, ts := range e.failures {
		if ts.After(cutoff) {
			valid = append(valid, ts)
		}
	}
	valid = append(valid, now)
	e.failures = valid

	if len(e.failures) >= l.maxAttempts {
		e.blockedUntil = now.Add(l.lockout)
		e.failures = nil
		return 0, l.lockout
	}

	return l.maxAttempts - len(e.failures), 0
}

func (l *LoginRateLimiter) RecordSuccess(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, key)
}

func ClientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		parts := strings.Split(xff, ",")
		if ip := strings.TrimSpace(parts[0]); ip != "" {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	if r.RemoteAddr != "" {
		return r.RemoteAddr
	}
	return "unknown"
}
