package cache

import (
	"container/list"
	"sync"
	"time"

	"github.com/miekg/dns"
)

// Entry represents a cached DNS response.
type Entry struct {
	Msg       *dns.Msg
	ExpiresAt time.Time
}

// IsExpired returns true if the entry has expired.
func (e *Entry) IsExpired() bool {
	return time.Now().After(e.ExpiresAt)
}

// Cache is a thread-safe, TTL-aware DNS cache with LRU eviction.
type Cache struct {
	mu         sync.RWMutex
	maxEntries int
	items      map[string]*list.Element
	lru        *list.List
	enabled    bool
}

// lruEntry pairs a cache key with its entry for LRU tracking.
type lruEntry struct {
	key   string
	entry *Entry
}

// New creates a new Cache with the specified maximum entries.
func New(maxEntries int, enabled bool) *Cache {
	return &Cache{
		maxEntries: maxEntries,
		items:      make(map[string]*list.Element),
		lru:        list.New(),
		enabled:    enabled,
	}
}

// Key generates a cache key from a DNS question.
func Key(q dns.Question) string {
	return q.Name + ":" + dns.TypeToString[q.Qtype] + ":" + dns.ClassToString[q.Qclass]
}

// Get retrieves a cached response for the given question.
// Returns nil if not found or expired.
func (c *Cache) Get(q dns.Question) *dns.Msg {
	if !c.enabled {
		return nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	key := Key(q)
	elem, ok := c.items[key]
	if !ok {
		return nil
	}

	entry := elem.Value.(*lruEntry).entry
	if entry.IsExpired() {
		c.removeElement(elem)
		return nil
	}

	// Move to front (most recently used)
	c.lru.MoveToFront(elem)

	// Return a copy with adjusted TTLs
	return c.adjustTTL(entry)
}

// Set stores a DNS response in the cache.
func (c *Cache) Set(q dns.Question, msg *dns.Msg, defaultTTL time.Duration) {
	if !c.enabled || msg == nil {
		return
	}

	// Calculate TTL from response
	ttl := c.calculateTTL(msg, defaultTTL)
	if ttl <= 0 {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	key := Key(q)

	// Update existing entry
	if elem, ok := c.items[key]; ok {
		c.lru.MoveToFront(elem)
		le := elem.Value.(*lruEntry)
		le.entry = &Entry{
			Msg:       msg.Copy(),
			ExpiresAt: time.Now().Add(ttl),
		}
		return
	}

	// Evict LRU if at capacity
	for c.lru.Len() >= c.maxEntries {
		c.removeOldest()
	}

	// Add new entry
	entry := &Entry{
		Msg:       msg.Copy(),
		ExpiresAt: time.Now().Add(ttl),
	}
	elem := c.lru.PushFront(&lruEntry{key: key, entry: entry})
	c.items[key] = elem
}

// calculateTTL finds the minimum TTL from the response RRs.
func (c *Cache) calculateTTL(msg *dns.Msg, defaultTTL time.Duration) time.Duration {
	minTTL := uint32(0)

	for _, rr := range msg.Answer {
		if ttl := rr.Header().Ttl; minTTL == 0 || ttl < minTTL {
			minTTL = ttl
		}
	}

	for _, rr := range msg.Ns {
		if ttl := rr.Header().Ttl; minTTL == 0 || ttl < minTTL {
			minTTL = ttl
		}
	}

	for _, rr := range msg.Extra {
		if rr.Header().Rrtype == dns.TypeOPT {
			continue // Skip OPT pseudo-record
		}
		if ttl := rr.Header().Ttl; minTTL == 0 || ttl < minTTL {
			minTTL = ttl
		}
	}

	if minTTL == 0 {
		// NXDOMAIN or no RRs: use negative caching TTL
		if msg.Rcode == dns.RcodeNameError {
			return defaultTTL / 2
		}
		return defaultTTL
	}

	return time.Duration(minTTL) * time.Second
}

// adjustTTL returns a copy of the cached message with adjusted TTLs.
func (c *Cache) adjustTTL(entry *Entry) *dns.Msg {
	msg := entry.Msg.Copy()
	remaining := time.Until(entry.ExpiresAt)
	if remaining <= 0 {
		return nil
	}

	ttl := uint32(remaining.Seconds())

	for _, rr := range msg.Answer {
		rr.Header().Ttl = ttl
	}
	for _, rr := range msg.Ns {
		rr.Header().Ttl = ttl
	}
	for _, rr := range msg.Extra {
		if rr.Header().Rrtype != dns.TypeOPT {
			rr.Header().Ttl = ttl
		}
	}

	return msg
}

// removeElement removes an element from the cache.
func (c *Cache) removeElement(elem *list.Element) {
	c.lru.Remove(elem)
	le := elem.Value.(*lruEntry)
	delete(c.items, le.key)
}

// removeOldest removes the oldest (least recently used) entry.
func (c *Cache) removeOldest() {
	elem := c.lru.Back()
	if elem != nil {
		c.removeElement(elem)
	}
}

// Len returns the number of entries in the cache.
func (c *Cache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.lru.Len()
}

// Clear removes all entries from the cache.
func (c *Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = make(map[string]*list.Element)
	c.lru.Init()
}
