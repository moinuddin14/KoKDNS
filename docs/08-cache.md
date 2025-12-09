# Cache Component

---

## File: `internal/cache/cache.go`

In-memory, TTL-aware LRU cache.

---

## Why Cache?

| Without Cache | With Cache |
|---------------|------------|
| Every query → upstream | Most queries → instant |
| Higher latency | Sub-millisecond response |
| More bandwidth | Reduced load |
| Rate limit risk | Fewer external requests |

---

## Cache Structure

```go
type Cache struct {
    mu         sync.RWMutex
    maxEntries int
    items      map[string]*list.Element
    lru        *list.List
    enabled    bool
}
```

---

## LRU: Least Recently Used

```
Most Recent                      Least Recent
    ↓                                ↓
┌───────┬───────┬───────┬───────┬───────┐
│ NEW   │       │       │       │ OLD   │ → Evict
└───────┴───────┴───────┴───────┴───────┘

On access: move to front
On insert (full): remove from back
```

---

## Cache Key Generation

```go
func Key(q dns.Question) string {
    return q.Name + ":" + dns.TypeToString[q.Qtype] + ":" + dns.ClassToString[q.Qclass]
}

// Example: "google.com.:A:IN"
```

Unique per name + type + class.

---

## TTL-Aware Expiration

```go
type Entry struct {
    Msg       *dns.Msg
    ExpiresAt time.Time
}

func (e *Entry) IsExpired() bool {
    return time.Now().After(e.ExpiresAt)
}
```

Respects the TTL returned by upstream DNS.

---

## TTL Adjustment on Retrieval

```go
func (c *Cache) adjustTTL(entry *Entry) *dns.Msg {
    msg := entry.Msg.Copy()
    remaining := time.Until(entry.ExpiresAt)
    ttl := uint32(remaining.Seconds())

    for _, rr := range msg.Answer {
        rr.Header().Ttl = ttl  // Adjusted!
    }
    return msg
}
```

**Client sees accurate remaining TTL!**

---

## Thread Safety

```go
func (c *Cache) Get(q dns.Question) *dns.Msg {
    c.mu.Lock()         // Write lock (we may modify LRU)
    defer c.mu.Unlock()

    // ... get and move to front
}

func (c *Cache) Len() int {
    c.mu.RLock()        // Read lock
    defer c.mu.RUnlock()
    return c.lru.Len()
}
```

---

## Negative Caching

```go
if msg.Rcode == dns.RcodeNameError {
    // NXDOMAIN: domain doesn't exist
    return defaultTTL / 2  // Cache for less time
}
```

Caches "doesn't exist" responses too!
