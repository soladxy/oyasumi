package middleware

import (
	"testing"
	"time"
)

func TestRateLimiterAllowAndRefill(t *testing.T) {
	l := newRateLimiter(2, 2)
	now := time.Unix(0, 0)

	if _, ok := l.allow("a", now); !ok {
		t.Fatal("first request should be allowed")
	}
	if _, ok := l.allow("a", now); !ok {
		t.Fatal("second request should use burst capacity")
	}
	retry, ok := l.allow("a", now)
	if ok {
		t.Fatal("third immediate request should be rejected")
	}
	if retry != 500*time.Millisecond {
		t.Fatalf("retry after = %v, want 500ms", retry)
	}

	if _, ok := l.allow("b", now); !ok {
		t.Fatal("other key should have its own bucket")
	}
	if _, ok := l.allow("a", now.Add(500*time.Millisecond)); !ok {
		t.Fatal("request should be allowed after one token refills")
	}
}

func TestRateLimiterSweepFullBuckets(t *testing.T) {
	l := newRateLimiter(2, 2)
	now := time.Unix(0, 0)

	if _, ok := l.allow("a", now); !ok {
		t.Fatal("request should be allowed")
	}
	l.sweep(now.Add(500 * time.Millisecond))
	if _, ok := l.buckets["a"]; !ok {
		t.Fatal("partially empty bucket should be kept")
	}
	l.sweep(now.Add(time.Second))
	if _, ok := l.buckets["a"]; ok {
		t.Fatal("full bucket should be removed")
	}
}
