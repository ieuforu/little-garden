package httpapi

import (
	"sync"
	"time"
)

type bucket struct {
	tokens  float64
	touched time.Time
}

type tokenBucket struct {
	mu      sync.Mutex
	tokens  float64
	touched time.Time
	rate    float64
	burst   float64
}

func newTokenBucket(rate, burst float64) *tokenBucket {
	return &tokenBucket{tokens: burst, rate: rate, burst: burst}
}

func (b *tokenBucket) refillLocked(now time.Time) float64 {
	if b.touched.IsZero() {
		return b.tokens
	}
	elapsed := max(0.0, now.Sub(b.touched).Seconds())
	return min(b.burst, b.tokens+elapsed*b.rate)
}

func (b *tokenBucket) allow() bool {
	now := time.Now()
	b.mu.Lock()
	defer b.mu.Unlock()
	tokens := b.refillLocked(now)
	b.touched = now
	if tokens < 1 {
		b.tokens = tokens
		return false
	}
	b.tokens = tokens - 1
	return true
}

type limiter struct {
	mu        sync.Mutex
	items     map[string]bucket
	capacity  int
	nextSweep time.Time
}

func newLimiter(capacity int) *limiter {
	return &limiter{items: make(map[string]bucket), capacity: capacity}
}

func (l *limiter) sweepLocked(now time.Time) {
	if now.After(l.nextSweep) {
		for key, value := range l.items {
			if now.Sub(value.touched) > 30*time.Minute {
				delete(l.items, key)
			}
		}
		l.nextSweep = now.Add(time.Minute)
	}
}

func (l *limiter) checkLocked(now time.Time, key string, rate, burst float64) (bucket, bool) {
	l.sweepLocked(now)
	b, ok := l.items[key]
	if !ok {
		if len(l.items) >= l.capacity {
			return bucket{}, false
		}
		b = bucket{tokens: burst, touched: now}
	} else {
		elapsed := max(0.0, now.Sub(b.touched).Seconds())
		b.tokens = min(burst, b.tokens+elapsed*rate)
		b.touched = now
	}
	if b.tokens < 1 {
		if ok {
			l.items[key] = b
		}
		return bucket{}, false
	}
	return b, true
}

func (l *limiter) commitLocked(key string, b bucket) {
	b.tokens--
	l.items[key] = b
}

// Unknown keys fail closed when full; never evict an active attacker's depleted bucket.
func (l *limiter) allow(key string, rate, burst float64) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	b, ok := l.checkLocked(time.Now(), key, rate, burst)
	if !ok {
		return false
	}
	l.commitLocked(key, b)
	return true
}

type keyedLimit struct {
	limiter *limiter
	key     string
	rate    float64
	burst   float64
}

// allowRequest checks the non-evictable global bucket first and verifies all scoped
// buckets before consuming any token, so global exhaustion never inserts IP keys or
// burns a visitor's planting budget.
func allowRequest(global *tokenBucket, scoped ...keyedLimit) bool {
	now := time.Now()
	global.mu.Lock()
	defer global.mu.Unlock()
	gTokens := global.refillLocked(now)
	if gTokens < 1 {
		global.tokens = gTokens
		global.touched = now
		return false
	}
	for i := range scoped {
		duplicate := false
		for j := 0; j < i; j++ {
			if scoped[j].limiter == scoped[i].limiter {
				duplicate = true
				break
			}
		}
		if !duplicate {
			scoped[i].limiter.mu.Lock()
			defer scoped[i].limiter.mu.Unlock()
		}
	}
	var stack [4]bucket
	ready := stack[:0]
	if len(scoped) <= len(stack) {
		ready = stack[:len(scoped)]
	} else {
		ready = make([]bucket, len(scoped))
	}
	for i, s := range scoped {
		b, ok := s.limiter.checkLocked(now, s.key, s.rate, s.burst)
		if !ok {
			return false
		}
		ready[i] = b
	}
	global.tokens = gTokens - 1
	global.touched = now
	for i, s := range scoped {
		s.limiter.commitLocked(s.key, ready[i])
	}
	return true
}

type connectionBudget struct {
	mu              sync.Mutex
	count, max      int
	byIP, byVisitor map[string]int
}

func (b *connectionBudget) acquire(ip, visitor string) (func(), bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.count >= b.max || b.byIP[ip] >= 8 || (visitor != "" && b.byVisitor[visitor] >= 2) {
		return nil, false
	}
	b.count++
	b.byIP[ip]++
	if visitor != "" {
		b.byVisitor[visitor]++
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			b.mu.Lock()
			defer b.mu.Unlock()
			b.count--
			b.byIP[ip]--
			if b.byIP[ip] == 0 {
				delete(b.byIP, ip)
			}
			if visitor != "" {
				b.byVisitor[visitor]--
				if b.byVisitor[visitor] == 0 {
					delete(b.byVisitor, visitor)
				}
			}
		})
	}, true
}
