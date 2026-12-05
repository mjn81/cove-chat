package federation

import (
	"context"
	"sync"
	"time"
)

// maxTracked bounds the in-memory tables below, so a flood of made-up names cannot grow them without end.
const maxTracked = 100_000

// buckets is a set of token buckets by key.
type buckets struct {
	mu    sync.Mutex
	rate  float64
	burst float64
	m     map[string]*bucket
}

type bucket struct {
	tokens float64
	at     time.Time
}

func newBuckets(rate, burst float64) *buckets {
	return &buckets{rate: rate, burst: burst, m: map[string]*bucket{}}
}

// allow takes one token from key's bucket and reports whether there was one.
func (b *buckets) allow(key string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	e := b.m[key]
	if e == nil {
		if len(b.m) >= maxTracked {
			// Drop the buckets that have refilled; they behave like new ones.
			for k, old := range b.m {
				if now.Sub(old.at).Seconds()*b.rate >= b.burst {
					delete(b.m, k)
				}
			}
			if len(b.m) >= maxTracked {
				return false
			}
		}
		e = &bucket{tokens: b.burst, at: now}
		b.m[key] = e
	}
	e.tokens = min(b.burst, e.tokens+now.Sub(e.at).Seconds()*b.rate)
	e.at = now
	if e.tokens < 1 {
		return false
	}
	e.tokens--
	return true
}

// nonceTTL covers the whole time a request stays acceptable: the window on either side of the clock.
const nonceTTL = 2 * signatureWindow

// expiringSet remembers keys for a while.
type expiringSet struct {
	mu     sync.Mutex
	m      map[string]time.Time
	pruned time.Time
}

func newExpiringSet() *expiringSet { return &expiringSet{m: map[string]time.Time{}} }

// add records key until ttl has passed. It reports false when the key is already there, or when the table is full
// (refusing is the safe answer for a replay check).
func (s *expiringSet) add(key string, ttl time.Duration) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if now.Sub(s.pruned) > time.Minute || len(s.m) >= maxTracked {
		for k, exp := range s.m {
			if now.After(exp) {
				delete(s.m, k)
			}
		}
		s.pruned = now
	}
	if exp, ok := s.m[key]; ok && now.Before(exp) {
		return false
	}
	if len(s.m) >= maxTracked {
		return false
	}
	s.m[key] = now.Add(ttl)
	return true
}

// Shared is what a cluster of servers shares for federation; *cluster.Node implements it.
type Shared interface {
	SetNX(ctx context.Context, key, value string, ttl time.Duration) (bool, error)
	Take(ctx context.Context, key string, rate float64, burst int) (bool, error)
	HashName(value string) string
}
