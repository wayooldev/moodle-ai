package ratelimit

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

type FailPolicy string

const (
	FailClosed FailPolicy = "closed"
	FailOpen   FailPolicy = "open"
)

type Result struct {
	Success   bool
	Limit     int
	Remaining int
	Reset     int64
}

type Limiter struct {
	prefix     string
	limit      int
	window     time.Duration
	failPolicy FailPolicy
	redis      *redis.Client
	mu         sync.Mutex
	memory     map[string]bucket
}

type bucket struct {
	count int
	reset time.Time
}

func New(prefix string, limit int, window time.Duration, failPolicy FailPolicy, redisURL string) *Limiter {
	l := &Limiter{
		prefix:     prefix,
		limit:      limit,
		window:     window,
		failPolicy: failPolicy,
		memory:     map[string]bucket{},
	}
	if redisURL != "" {
		opt, err := redis.ParseURL(redisURL)
		if err == nil {
			l.redis = redis.NewClient(opt)
		}
	}
	return l
}

func WriteLimiter(redisURL string) *Limiter {
	return New("write", 20, time.Minute, FailClosed, redisURL)
}

func ChatLimiter(redisURL string) *Limiter {
	return New("chat", 20, time.Minute, FailClosed, redisURL)
}

func MCPLimiter(redisURL string) *Limiter {
	return New("mcp", 60, time.Minute, FailOpen, redisURL)
}

func TokenLimiter(redisURL string) *Limiter {
	return New("token", 20, time.Minute, FailClosed, redisURL)
}

func Key(userID, clientID, ip string) string {
	if userID != "" {
		return "user:" + userID
	}
	if clientID != "" {
		return "client:" + clientID
	}
	if ip != "" {
		return "ip:" + ip
	}
	return "ip:unknown"
}

func (l *Limiter) Limit(ctx context.Context, identifier string) Result {
	if ctx == nil {
		ctx = context.Background()
	}
	if identifier == "" {
		identifier = "unknown"
	}
	if l.redis != nil {
		res, err := l.limitRedis(ctx, identifier)
		if err == nil {
			return res
		}
		if l.failPolicy == FailOpen {
			return Result{Success: true, Limit: l.limit, Remaining: l.limit, Reset: time.Now().Add(l.window).UnixMilli()}
		}
		return Result{Success: false, Limit: l.limit, Remaining: 0, Reset: time.Now().Add(l.window).UnixMilli()}
	}
	return l.limitMemory(identifier)
}

func (l *Limiter) limitRedis(ctx context.Context, identifier string) (Result, error) {
	key := fmt.Sprintf("moodle-ai:%s:%s", l.prefix, identifier)
	n, err := l.redis.Incr(ctx, key).Result()
	if err != nil {
		return Result{}, err
	}
	if n == 1 {
		_ = l.redis.Expire(ctx, key, l.window).Err()
	}
	ttl, _ := l.redis.PTTL(ctx, key).Result()
	reset := time.Now().Add(ttl).UnixMilli()
	remaining := l.limit - int(n)
	if remaining < 0 {
		remaining = 0
	}
	return Result{Success: int(n) <= l.limit, Limit: l.limit, Remaining: remaining, Reset: reset}, nil
}

func (l *Limiter) limitMemory(identifier string) Result {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	key := identifier
	b, ok := l.memory[key]
	if !ok || !b.reset.After(now) {
		b = bucket{count: 0, reset: now.Add(l.window)}
	}
	b.count++
	l.memory[key] = b
	remaining := l.limit - b.count
	if remaining < 0 {
		remaining = 0
	}
	return Result{Success: b.count <= l.limit, Limit: l.limit, Remaining: remaining, Reset: b.reset.UnixMilli()}
}

func (l *Limiter) ResetMemory() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.memory = map[string]bucket{}
}
