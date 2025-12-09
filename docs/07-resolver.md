# Upstream Resolver

---

## File: `internal/resolver/upstream.go`

Forwards queries to external DNS servers.

---

## Upstream Structure

```go
type Upstream struct {
    servers   []string          // ["8.8.8.8:53", "1.1.1.1:53"]
    timeout   time.Duration
    client    *dns.Client       // UDP
    tcpClient *dns.Client       // TCP fallback
    current   uint64            // Round-robin counter
    logger    *logging.Logger
}
```

---

## Round-Robin Selection

```go
func (u *Upstream) Resolve(ctx context.Context, req *dns.Msg) (*dns.Msg, error) {
    // Atomic increment for thread-safe round-robin
    start := atomic.AddUint64(&u.current, 1) - 1

    for i := 0; i < len(u.servers); i++ {
        idx := int((start + uint64(i)) % uint64(len(u.servers)))
        server := u.servers[idx]

        resp, err := u.resolveWithServer(ctx, req, server)
        if err == nil {
            return resp, nil
        }
        // Try next server on failure...
    }
    return nil, ErrAllUpstreamsFailed
}
```

---

## Why Round-Robin?

```
Request 1 → 8.8.8.8
Request 2 → 1.1.1.1
Request 3 → 9.9.9.9
Request 4 → 8.8.8.8  (wraps around)
```

- **Load distribution**
- **Automatic failover**
- **No single point of failure**

---

## TCP Fallback

```go
func (u *Upstream) resolveWithServer(...) (*dns.Msg, error) {
    // Try UDP first (fast)
    resp, _, err := u.client.ExchangeContext(ctx, req, server)
    if err != nil {
        return nil, err
    }

    // TCP fallback if truncated
    if resp.Truncated {
        resp, _, err = u.tcpClient.ExchangeContext(ctx, req, server)
    }

    return resp, nil
}
```

---

## Why TCP Fallback?

UDP has a 512-byte limit (or 4096 with EDNS0).

When response is too large:
1. Server sets `TC` (truncated) flag
2. Client retries over TCP
3. Full response received

**Common with DNSSEC signatures!**

---

## Error Handling Strategy

```go
var (
    ErrNoUpstreams       = errors.New("no upstream servers configured")
    ErrAllUpstreamsFailed = errors.New("all upstream servers failed")
)
```

- Clear, actionable error messages
- Logs each upstream failure
- Returns combined error with context
