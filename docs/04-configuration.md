# Configuration Component

---

## File: `internal/config/config.go`

Handles all configuration loading and validation.

---

## Configuration Structure

```go
type Config struct {
    Listen   ListenConfig
    Upstream UpstreamConfig
    Cache    CacheConfig
    Logging  LoggingConfig
}
```

---

## Listen Configuration

```go
type ListenConfig struct {
    Address   string   // "0.0.0.0"
    Port      int      // 15353
    Protocols []string // ["udp", "tcp"]
}
```

**Note:** Port 15353 avoids conflict with macOS mDNSResponder (5353)

---

## Upstream Configuration

```go
type UpstreamConfig struct {
    Servers []string      // ["8.8.8.8:53", "1.1.1.1:53"]
    Timeout time.Duration // 5s
}
```

Multiple servers for redundancy and round-robin.

---

## YAML Configuration

```yaml
listen:
  address: "0.0.0.0"
  port: 15353
  protocols: [udp, tcp]

upstream:
  servers:
    - "8.8.8.8:53"
    - "1.1.1.1:53"
  timeout: 5s

cache:
  enabled: true
  max_entries: 10000
  default_ttl: 300s

logging:
  level: "info"
  format: "text"
```

---

## Environment Overrides

```go
func (c *Config) applyEnvOverrides() {
    if addr := os.Getenv("KOKDNS_LISTEN_ADDRESS"); addr != "" {
        c.Listen.Address = addr
    }
    if port := os.Getenv("KOKDNS_LISTEN_PORT"); port != "" {
        // parse and set...
    }
}
```

**Twelve-Factor App compliance!**

---

## Validation

```go
func (c *Config) Validate() error {
    if c.Listen.Port < 1 || c.Listen.Port > 65535 {
        return fmt.Errorf("invalid port: %d", c.Listen.Port)
    }
    if len(c.Upstream.Servers) == 0 {
        return fmt.Errorf("no upstream servers")
    }
    // ... more checks
    return nil
}
```

**Fail fast with clear error messages!**
