package middleware

import (
	"math"
	"strconv"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/soladxy/oyasumi/internal/pkg/errs"
)

// RateLimitConfig 配置按客户端 IP 的令牌桶限流。
type RateLimitConfig struct {
	Rate  float64 // 每秒补充的令牌数
	Burst int     // 令牌桶容量（瞬时允许的请求数）
}

type rateLimiter struct {
	rate       float64
	burst      float64
	refill     time.Duration // 从空桶补满所需时间
	sweepEvery time.Duration
	mu         sync.Mutex
	buckets    map[string]*bucket
	lastSweep  time.Time
}

type bucket struct {
	tokens  float64
	updated time.Time
}

// RateLimit 按客户端 IP 限流，超限返回 429 和 Retry-After。
func RateLimit(cfg RateLimitConfig) fiber.Handler {
	l := newRateLimiter(cfg.Rate, cfg.Burst)
	return func(c fiber.Ctx) error {
		retryAfter, ok := l.allow(c.IP(), time.Now())
		if !ok {
			seconds := int(math.Ceil(retryAfter.Seconds()))
			if seconds < 1 {
				seconds = 1
			}
			c.Set(fiber.HeaderRetryAfter, strconv.Itoa(seconds))
			return errs.RateLimitErr
		}
		return c.Next()
	}
}

func newRateLimiter(rate float64, burst int) *rateLimiter {
	if rate <= 0 {
		rate = 1
	}
	if burst < 1 {
		burst = 1
	}
	refill := time.Duration(math.Ceil(float64(burst) / rate * float64(time.Second)))
	sweepEvery := min(time.Minute, max(time.Second, refill))
	return &rateLimiter{
		rate:       rate,
		burst:      float64(burst),
		refill:     refill,
		sweepEvery: sweepEvery,
		buckets:    make(map[string]*bucket),
		lastSweep:  time.Now(),
	}
}

func (l *rateLimiter) allow(key string, now time.Time) (time.Duration, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if now.Sub(l.lastSweep) >= l.sweepEvery {
		l.sweep(now)
		l.lastSweep = now
	}

	b := l.buckets[key]
	if b == nil {
		b = &bucket{tokens: l.burst, updated: now}
		l.buckets[key] = b
	}
	if elapsed := now.Sub(b.updated).Seconds(); elapsed > 0 {
		b.tokens = math.Min(l.burst, b.tokens+elapsed*l.rate)
		b.updated = now
	}
	if b.tokens < 1 {
		retry := time.Duration(math.Ceil((1 - b.tokens) / l.rate * float64(time.Second)))
		return retry, false
	}
	b.tokens--
	return 0, true
}

// sweep 删除已经补满的桶；重置为满桶后状态与保留时等价。
func (l *rateLimiter) sweep(now time.Time) {
	for key, b := range l.buckets {
		if now.Sub(b.updated) >= l.refill {
			delete(l.buckets, key)
		}
	}
}
