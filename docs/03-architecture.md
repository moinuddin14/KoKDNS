# Project Architecture

---

## High-Level Overview

```
                    ┌─────────────────────────────────────┐
                    │              KoKDNS                  │
                    │                                      │
   DNS Query        │  ┌─────────┐    ┌──────────────┐    │
  ──────────────────┼─▶│ Handler │───▶│    Cache     │    │
   (UDP/TCP)        │  └────┬────┘    └──────────────┘    │
                    │       │              │               │
                    │       │ miss         │ hit           │
                    │       ▼              ▼               │
                    │  ┌─────────────────────────────┐    │
   DNS Response     │  │      Upstream Resolver      │    │
  ◀─────────────────┼──│   (8.8.8.8, 1.1.1.1, etc)   │    │
                    │  └─────────────────────────────┘    │
                    └─────────────────────────────────────┘
```

---

## Project Structure

```
KoKDNS/
├── cmd/
│   └── kokdns/
│       └── main.go          ← Entry point
├── internal/
│   ├── config/              ← Configuration
│   ├── server/              ← UDP/TCP listeners
│   ├── handler/             ← Query routing
│   ├── resolver/            ← Upstream forwarding
│   ├── cache/               ← LRU cache
│   └── logging/             ← Structured logs
├── configs/
│   └── kokdns.yaml          ← Default config
├── go.mod
└── Makefile
```

---

## Why This Structure?

### `cmd/` — Entry Points
- One binary per subdirectory
- Minimal code, just wiring

### `internal/` — Private Packages
- Cannot be imported externally
- Clean encapsulation

### `configs/` — Configuration Files
- Separate from code
- Easy to customize

---

## Component Diagram

```
┌──────────────┐
│    main.go   │
└──────┬───────┘
       │ creates
       ▼
┌──────────────┐    ┌──────────────┐
│    Server    │───▶│   Handler    │
└──────────────┘    └──────┬───────┘
                           │ uses
              ┌────────────┼────────────┐
              ▼            ▼            ▼
        ┌─────────┐  ┌─────────┐  ┌─────────┐
        │  Cache  │  │Resolver │  │ Logger  │
        └─────────┘  └─────────┘  └─────────┘
```

---

## Data Flow

1. **Client** sends DNS query (UDP or TCP)
2. **Server** receives and dispatches to Handler
3. **Handler** checks Cache
4. **Cache Hit?** Return immediately
5. **Cache Miss?** Forward to Upstream Resolver
6. **Resolver** queries 8.8.8.8, 1.1.1.1, etc.
7. **Response** cached and returned to client
