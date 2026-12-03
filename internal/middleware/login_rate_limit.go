package middleware

import (
	"crypto/sha256"
	"fmt"
	"math"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type loginBucket struct {
	failures []time.Time
	inFlight int
}

// LoginRateLimiter tracks failed attempts per remote IP and normalized username.
type LoginRateLimiter struct {
	mu        sync.Mutex
	buckets   map[string]*loginBucket
	max       int
	window    time.Duration
	nextSweep time.Time
}

// NewLoginRateLimiter creates a process-local login rate limiter.
func NewLoginRateLimiter(maxAttempts int, window time.Duration) *LoginRateLimiter {
	return &LoginRateLimiter{
		buckets: make(map[string]*loginBucket),
		max:     maxAttempts,
		window:  window,
	}
}

// Middleware blocks login attempts after the configured number of failures.
func (l *LoginRateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			next.ServeHTTP(w, r)
			return
		}

		key := loginRateLimitKey(r.RemoteAddr, r.FormValue("username"))
		allowed, retryAfter := l.begin(key)
		if !allowed {
			w.Header().Set("Retry-After", fmt.Sprintf("%d", max(1, int(math.Ceil(retryAfter.Seconds())))))
			http.Error(w, "Login gagal. Coba lagi setelah beberapa saat.", http.StatusTooManyRequests)
			return
		}

		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		finished := false
		defer func() {
			if !finished {
				l.finish(key, false, false)
			}
		}()

		next.ServeHTTP(recorder, r)
		l.finish(
			key,
			recorder.status == http.StatusUnauthorized,
			recorder.status == http.StatusSeeOther,
		)
		finished = true
	})
}

func (l *LoginRateLimiter) begin(key string) (bool, time.Duration) {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()

	if !now.Before(l.nextSweep) {
		l.removeExpired(now)
		l.nextSweep = now.Add(min(l.window, time.Minute))
	}

	bucket := l.buckets[key]
	if bucket == nil {
		bucket = &loginBucket{}
		l.buckets[key] = bucket
	}
	bucket.failures = activeFailures(bucket.failures, now, l.window)
	if len(bucket.failures)+bucket.inFlight >= l.max {
		retryAfter := l.window
		if len(bucket.failures) > 0 {
			retryAfter = bucket.failures[0].Add(l.window).Sub(now)
		}
		return false, max(retryAfter, time.Second)
	}
	bucket.inFlight++
	return true, 0
}

func (l *LoginRateLimiter) finish(key string, failed, succeeded bool) {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()

	bucket := l.buckets[key]
	if bucket == nil {
		return
	}
	if bucket.inFlight > 0 {
		bucket.inFlight--
	}
	if succeeded {
		bucket.failures = nil
	} else if failed {
		bucket.failures = append(activeFailures(bucket.failures, now, l.window), now)
	}
	if len(bucket.failures) == 0 && bucket.inFlight == 0 {
		delete(l.buckets, key)
	}
}

func (l *LoginRateLimiter) removeExpired(now time.Time) {
	for key, bucket := range l.buckets {
		bucket.failures = activeFailures(bucket.failures, now, l.window)
		if len(bucket.failures) == 0 && bucket.inFlight == 0 {
			delete(l.buckets, key)
		}
	}
}

func activeFailures(failures []time.Time, now time.Time, window time.Duration) []time.Time {
	firstActive := 0
	for firstActive < len(failures) && !now.Before(failures[firstActive].Add(window)) {
		firstActive++
	}
	return failures[firstActive:]
}

func loginRateLimitKey(remoteAddr, username string) string {
	ip, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		ip = remoteAddr
	}
	key := strings.ToLower(strings.TrimSpace(username))
	sum := sha256.Sum256([]byte(strings.ToLower(ip) + "\x00" + key))
	return fmt.Sprintf("%x", sum)
}
