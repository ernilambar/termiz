package notify

import (
	"testing"
	"time"
)

func TestLimiterDropsBursts(t *testing.T) {
	clock := time.Unix(1000, 0)
	limiter := NewLimiter(time.Second)
	limiter.now = func() time.Time { return clock }

	if !limiter.Allow() {
		t.Fatal("first notification dropped")
	}
	if limiter.Allow() {
		t.Error("second notification in the same instant allowed")
	}

	clock = clock.Add(999 * time.Millisecond)
	if limiter.Allow() {
		t.Error("notification inside the interval allowed")
	}

	clock = clock.Add(time.Millisecond)
	if !limiter.Allow() {
		t.Error("notification after the interval dropped")
	}
}
