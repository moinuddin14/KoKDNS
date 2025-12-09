# Main Entry Point

---

## File: `cmd/kokdns/main.go`

Wires everything together.

---

## CLI Flags

```go
func main() {
    configPath := flag.String("config", "", "Path to configuration file")
    listenPort := flag.Int("port", 0, "Override listen port")
    verbose    := flag.Bool("verbose", false, "Enable debug logging")
    showVersion := flag.Bool("version", false, "Show version and exit")
    flag.Parse()
}
```

---

## Version Information

```go
var (
    version = "dev"
    commit  = "unknown"
)

if *showVersion {
    fmt.Printf("kokdns %s (commit: %s)\n", version, commit)
    os.Exit(0)
}
```

Injected at build time via linker flags!

---

## Initialization Flow

```go
// 1. Load configuration
cfg, err := config.Load(*configPath)

// 2. Initialize logger
logger := logging.New(logging.Options{...})

// 3. Initialize cache
dnsCache := cache.New(cfg.Cache.MaxEntries, cfg.Cache.Enabled)

// 4. Initialize upstream resolver
upstream, err := resolver.NewUpstream(cfg.Upstream.Servers, ...)

// 5. Initialize handler
h := handler.NewHandler(dnsCache, upstream, logger, ...)

// 6. Start server
srv := server.New(cfg.ListenAddr(), h, logger)
srv.Start(cfg.Listen.Protocols)
```

---

## Signal Handling

```go
// Wait for shutdown signal
sigChan := make(chan os.Signal, 1)
signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

sig := <-sigChan
logger.Info("received shutdown signal", "signal", sig.String())

// Graceful shutdown with timeout
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

srv.Shutdown(ctx)
```

---

## Graceful Shutdown Flow

```
1. SIGINT/SIGTERM received
2. Stop accepting new connections
3. Wait for in-flight requests (up to 10s)
4. Close all connections
5. Exit cleanly
```

**No dropped queries!**

---

## Why 10 Second Timeout?

- Long enough for most queries to complete
- Short enough to not delay deploys
- Configurable if needed
- Prevents hung shutdown
