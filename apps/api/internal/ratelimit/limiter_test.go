package ratelimit

import (
	"context"
	"testing"
	"time"
)

func TestMemoryLimitExceeded(t *testing.T) {
	l := New("test", 2, time.Minute, FailClosed, "")
	ctx := context.Background()
	if !l.Limit(ctx, "user:1").Success {
		t.Fatal("first should pass")
	}
	if !l.Limit(ctx, "user:1").Success {
		t.Fatal("second should pass")
	}
	if l.Limit(ctx, "user:1").Success {
		t.Fatal("third should 429")
	}
}

func TestFailClosedWithoutRedisBackend(t *testing.T) {
	l := New("token", 1, time.Minute, FailClosed, "redis://127.0.0.1:1/0")
	// Force redis client even if ping would fail; Limit should fail closed on error.
	res := l.Limit(context.Background(), "client:abc")
	if res.Success {
		t.Fatal("token limiter must fail closed when redis is unreachable")
	}
}
