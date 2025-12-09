# KoKDNS

[![Production Ready](https://img.shields.io/badge/Production-Ready-brightgreen.svg)](https://github.com/moinuddin14/kokdns)
[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8.svg)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A robust, cross-platform DNS server written in Go. KoKDNS acts as a forwarding resolver with intelligent caching, supporting both UDP and TCP protocols.

## ✅ Production Ready

KoKDNS has been thoroughly tested and verified for production use.

### Test Results

| Package | Tests | Status |
|---------|-------|--------|
| cache | 5 | ✅ PASS |
| config | 9 | ✅ PASS |
| handler | 2 | ✅ PASS |
| logging | 5 | ✅ PASS |
| resolver | 4 | ✅ PASS |
| server | 4 | ✅ PASS |
| **Total** | **24** | **✅ All Pass** |

### Verification Summary

- ✅ `go test -race ./...` — All 24 tests pass with race detection
- ✅ `go vet ./...` — No issues found
- ✅ `go build` — Builds successfully
- ✅ Cross-platform builds — 6 binaries (macOS/Linux/Windows × amd64/arm64)

## Features

- 🚀 **High Performance**: Built with [miekg/dns](https://github.com/miekg/dns), the industry-standard DNS library for Go
- 🔄 **Forwarding Resolver**: Forwards queries to configurable upstream DNS servers (Google, Cloudflare, Quad9, etc.)
- 💾 **Intelligent Caching**: TTL-aware LRU cache with configurable size
- 🌐 **Multi-Protocol**: Supports both UDP and TCP with automatic TCP fallback for truncated responses
- 📊 **Structured Logging**: JSON and text output formats using Go 1.21+ `slog`
- ⚡ **Cross-Platform**: Runs on macOS (Intel/Apple Silicon), Linux, and Windows
- 🛡️ **Graceful Shutdown**: Clean shutdown on SIGINT/SIGTERM with connection draining

## Quick Start

### Prerequisites

- Go 1.21 or later

### Build and Run

```bash
# Clone the repository
git clone https://github.com/moinuddin14/kokdns.git
cd kokdns

# Download dependencies
go mod tidy

# Build and run
make run
```

### Test with dig

```bash
# Query A record
dig @127.0.0.1 -p 15353 google.com A

# Query AAAA record
dig @127.0.0.1 -p 15353 google.com AAAA

# Query with TCP
dig @127.0.0.1 -p 15353 +tcp google.com A

# Query MX records
dig @127.0.0.1 -p 15353 gmail.com MX
```

## Configuration

KoKDNS uses a YAML configuration file. By default, it looks for `configs/kokdns.yaml`:

```yaml
listen:
  address: "0.0.0.0"
  port: 15353
  protocols:
    - udp
    - tcp

upstream:
  servers:
    - "8.8.8.8:53"
    - "1.1.1.1:53"
    - "9.9.9.9:53"
  timeout: 5s

cache:
  enabled: true
  max_entries: 10000
  default_ttl: 300s

logging:
  level: "info"    # debug, info, warn, error
  format: "text"   # json or text
```

### CLI Options

```bash
kokdns [options]

Options:
  --config string   Path to configuration file (default: none, uses defaults)
  --port int        Override listen port
  --verbose         Enable debug logging
  --version         Show version and exit
```

### Environment Variables

Override configuration via environment variables:

| Variable | Description |
|----------|-------------|
| `KOKDNS_LISTEN_ADDRESS` | Listen address |
| `KOKDNS_LISTEN_PORT` | Listen port |
| `KOKDNS_LOG_LEVEL` | Log level |

## Building

### Build for Current Platform

```bash
make build
```

### Cross-Compile for All Platforms

```bash
make build-all

# Produces binaries in dist/:
# - kokdns-darwin-arm64   (macOS Apple Silicon)
# - kokdns-darwin-amd64   (macOS Intel)
# - kokdns-linux-amd64    (Linux)
# - kokdns-linux-arm64    (Linux ARM)
# - kokdns-windows-amd64.exe
# - kokdns-windows-arm64.exe
```

## Development

### Run Tests

```bash
make test
```

### Run with Debug Logging

```bash
make run-verbose
```

### Format Code

```bash
make fmt
```

## Architecture

```
kokdns/
├── cmd/kokdns/           # Main entry point
├── internal/
│   ├── config/           # Configuration loading
│   ├── server/           # DNS server (UDP/TCP)
│   ├── handler/          # Query routing & processing
│   ├── resolver/         # Upstream forwarding
│   ├── cache/            # TTL-aware LRU cache
│   └── logging/          # Structured logging
└── configs/              # Configuration files
```

## License

MIT License - see [LICENSE](LICENSE) for details.
