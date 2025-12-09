# Logging Component

---

## File: `internal/logging/logger.go`

Structured logging with Go 1.21+ `log/slog`.

---

## Why slog?

- **In the standard library** (Go 1.21+)
- **Structured logging** (key-value pairs)
- **Multiple formats** (JSON, text)
- **Performance optimized**
- **Zero external dependencies**

---

## Logger Structure

```go
type Logger struct {
    *slog.Logger
}

type Options struct {
    Level  string    // "debug", "info", "warn", "error"
    Format string    // "json" or "text"
    Output io.Writer
}
```

---

## Creating a Logger

```go
func New(opts Options) *Logger {
    level := parseLevel(opts.Level)

    var handler slog.Handler
    switch opts.Format {
    case "json":
        handler = slog.NewJSONHandler(opts.Output, &slog.HandlerOptions{
            Level: level,
        })
    default:
        handler = slog.NewTextHandler(opts.Output, &slog.HandlerOptions{
            Level: level,
        })
    }

    return &Logger{slog.New(handler)}
}
```

---

## Text Output

```
time=2025-12-08T09:23:35.169+05:30 level=INFO msg="server started" protocol=udp address=0.0.0.0:15353
time=2025-12-08T09:23:35.201+05:30 level=DEBUG msg="query received" type=A name=google.com. client=127.0.0.1:52341
time=2025-12-08T09:23:35.245+05:30 level=DEBUG msg="cache miss" type=A name=google.com.
```

---

## JSON Output

```json
{"time":"2025-12-08T09:23:35.169+05:30","level":"INFO","msg":"server started","protocol":"udp","address":"0.0.0.0:15353"}
{"time":"2025-12-08T09:23:35.201+05:30","level":"DEBUG","msg":"query received","type":"A","name":"google.com.","client":"127.0.0.1:52341"}
```

**Perfect for log aggregation systems!**

---

## DNS-Specific Helpers

```go
func (l *Logger) QueryReceived(qtype, qname, client string) {
    l.Debug("query received",
        slog.String("type", qtype),
        slog.String("name", qname),
        slog.String("client", client),
    )
}

func (l *Logger) CacheHit(qtype, qname string) {
    l.Debug("cache hit",
        slog.String("type", qtype),
        slog.String("name", qname),
    )
}
```

---

## Log Levels

| Level | Use Case |
|-------|----------|
| **DEBUG** | Query details, cache hits/misses |
| **INFO** | Server start/stop, config loaded |
| **WARN** | Upstream timeout, retry |
| **ERROR** | Failed to bind, all upstreams down |
