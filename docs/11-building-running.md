# Building & Running

---

## Prerequisites

- **Go 1.21+** (for `log/slog`)
- **Make** (optional, for convenience)
- **dig** (for testing)

---

## Clone & Build

```bash
# Clone
git clone https://github.com/moinuddin14/kokdns.git
cd kokdns

# Download dependencies
go mod tidy

# Build
go build -o kokdns ./cmd/kokdns
```

---

## Running the Server

```bash
# With config file
./kokdns --config configs/kokdns.yaml

# With CLI overrides
./kokdns --port 5454 --verbose

# Using Makefile
make run
```

---

## Testing with dig

```bash
# A record
dig @127.0.0.1 -p 15353 google.com A

# AAAA record (IPv6)
dig @127.0.0.1 -p 15353 google.com AAAA

# MX record (mail servers)
dig @127.0.0.1 -p 15353 github.com MX

# TCP query
dig @127.0.0.1 -p 15353 +tcp example.com A

# Short output
dig @127.0.0.1 -p 15353 google.com +short
```

---

## Expected Output

```
$ dig @127.0.0.1 -p 15353 google.com A +short
142.251.43.142
```

```
$ dig @127.0.0.1 -p 15353 github.com MX +short
1 aspmx.l.google.com.
5 alt1.aspmx.l.google.com.
5 alt2.aspmx.l.google.com.
```

---

## Cross-Platform Builds

```bash
make build-all
```

**Output:**
```
dist/
├── kokdns-darwin-arm64      # macOS Apple Silicon
├── kokdns-darwin-amd64      # macOS Intel
├── kokdns-linux-amd64       # Linux x64
├── kokdns-linux-arm64       # Linux ARM
├── kokdns-windows-amd64.exe # Windows x64
└── kokdns-windows-arm64.exe # Windows ARM
```

---

## Makefile Targets

| Target | Description |
|--------|-------------|
| `make build` | Build for current platform |
| `make build-all` | Cross-compile all platforms |
| `make run` | Build and run |
| `make run-verbose` | Run with debug logging |
| `make test` | Run unit tests |
| `make clean` | Remove build artifacts |

---

## Running Tests

```bash
$ make test

=== RUN   TestCacheSetGet
--- PASS: TestCacheSetGet (0.00s)
=== RUN   TestCacheLRUEviction
--- PASS: TestCacheLRUEviction (0.00s)
=== RUN   TestValidation
--- PASS: TestValidation (0.00s)

ok  github.com/moinuddin14/kokdns/internal/cache   0.5s
ok  github.com/moinuddin14/kokdns/internal/config  1.0s
```
