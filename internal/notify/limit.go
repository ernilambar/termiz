package notify

import (
	"sync"
	"time"
)

// DefaultInterval is the minimum gap between two notifications.
const DefaultInterval = time.Second

// Limiter drops notifications that arrive faster than one per interval, so a
// program looping OSC 9 cannot flood the desktop or spawn a process per
// message.
type Limiter struct {
	interval time.Duration
	now      func() time.Time

	mu   sync.Mutex
	last time.Time
}

// NewLimiter returns a limiter that allows one notification per interval.
func NewLimiter(interval time.Duration) *Limiter {
	return &Limiter{interval: interval, now: time.Now}
}

// Allow reports whether a notification may be shown now, and records it if so.
func (l *Limiter) Allow() bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	if !l.last.IsZero() && now.Sub(l.last) < l.interval {
		return false
	}
	l.last = now
	return true
}
