# Handler Component

---

## File: `internal/handler/handler.go`

The brain of KoKDNS — routes queries and coordinates responses.

---

## Handler Structure

```go
type Handler struct {
    cache      *cache.Cache
    upstream   *resolver.Upstream
    logger     *logging.Logger
    defaultTTL time.Duration
}
```

---

## The dns.Handler Interface

```go
type Handler interface {
    ServeDNS(w ResponseWriter, r *Msg)
}
```

Similar to `http.Handler` — simple and powerful!

---

## Query Processing Flow

```go
func (h *Handler) ServeDNS(w dns.ResponseWriter, r *dns.Msg) {
    // 1. Validate request
    if len(r.Question) == 0 {
        h.sendError(w, r, dns.RcodeFormatError)
        return
    }

    q := r.Question[0]

    // 2. Check cache
    if cached := h.cache.Get(q); cached != nil {
        h.logger.CacheHit(...)
        h.sendResponse(w, r, cached)
        return
    }

    // 3. Forward to upstream
    resp, err := h.upstream.Resolve(ctx, r)

    // 4. Cache and respond
    h.cache.Set(q, resp, h.defaultTTL)
    h.sendResponse(w, r, resp)
}
```

---

## Error Handling

```go
func (h *Handler) sendError(w dns.ResponseWriter, req *dns.Msg, rcode int) {
    resp := new(dns.Msg)
    resp.SetRcode(req, rcode)
    w.WriteMsg(resp)
}
```

**DNS Response Codes:**
- `NOERROR` (0) — Success
- `FORMERR` (1) — Format error
- `SERVFAIL` (2) — Server failure
- `NXDOMAIN` (3) — Name doesn't exist

---

## EDNS0 Support

```go
// Handle EDNS0 (Extension DNS)
if opt := req.IsEdns0(); opt != nil {
    if respOpt := reply.IsEdns0(); respOpt == nil {
        reply.SetEdns0(opt.UDPSize(), opt.Do())
    }
}
```

Enables larger UDP packets (up to 4096 bytes).
