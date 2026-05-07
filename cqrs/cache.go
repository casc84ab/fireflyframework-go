package cqrs

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"sync"
	"time"
)

// QueryCache memoises query results by message type + JSON-encoded value.
// Mirrors the @Cacheable behaviour of the Java/.NET CQRS modules — only
// queries (read-only messages implementing the [Cacheable] interface)
// are cached; commands are passed through.
type QueryCache struct {
	mu      sync.RWMutex
	entries map[string]cacheEntry
}

type cacheEntry struct {
	value any
	exp   time.Time
}

// Cacheable is the optional interface a query implements when it wants
// to opt in to result caching. The TTL value is the time-to-live for
// the cached result.
type Cacheable interface {
	CacheTTL() time.Duration
}

// NewQueryCache returns an empty in-memory query cache.
func NewQueryCache() *QueryCache { return &QueryCache{entries: make(map[string]cacheEntry)} }

// Middleware returns a Middleware that consults the cache for any
// message implementing [Cacheable].
func (c *QueryCache) Middleware() Middleware {
	return func(next anyHandler) anyHandler {
		return func(ctx context.Context, msg any) (any, error) {
			cacheable, ok := msg.(Cacheable)
			if !ok {
				return next(ctx, msg)
			}
			ttl := cacheable.CacheTTL()
			key, err := keyOf(msg)
			if err != nil {
				return next(ctx, msg)
			}
			if v, ok := c.get(key); ok {
				return v, nil
			}
			res, err := next(ctx, msg)
			if err != nil {
				return res, err
			}
			c.set(key, res, ttl)
			return res, nil
		}
	}
}

// Invalidate removes any entry whose key starts with prefix — useful
// for invalidating a query family after a mutation.
func (c *QueryCache) Invalidate(prefix string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k := range c.entries {
		if hasPrefix(k, prefix) {
			delete(c.entries, k)
		}
	}
}

func (c *QueryCache) get(key string) (any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	if !e.exp.IsZero() && time.Now().After(e.exp) {
		return nil, false
	}
	return e.value, true
}

func (c *QueryCache) set(key string, value any, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	exp := time.Time{}
	if ttl > 0 {
		exp = time.Now().Add(ttl)
	}
	c.entries[key] = cacheEntry{value: value, exp: exp}
}

func keyOf(msg any) (string, error) {
	t := reflect.TypeOf(msg).String()
	b, err := json.Marshal(msg)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(b)
	return t + ":" + hex.EncodeToString(h[:]), nil
}

func hasPrefix(s, p string) bool { return len(s) >= len(p) && s[:len(p)] == p }
