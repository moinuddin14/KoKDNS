# DNS Server Component

---

## File: `internal/server/server.go`

The core listeners for UDP and TCP.

---

## Server Structure

```go
type Server struct {
    udpServer *dns.Server
    tcpServer *dns.Server
    handler   dns.Handler
    address   string
    logger    *logging.Logger
    started   bool
    mu        sync.Mutex
}
```

---

## The miekg/dns Library

```go
import "github.com/miekg/dns"
```

- **Industry standard** for DNS in Go
- Powers CoreDNS, used by Kubernetes
- Handles all DNS protocol details
- ~80K queries/second performance

---

## Starting the Server

```go
func (s *Server) Start(protocols []string) error {
    for _, proto := range protocols {
        switch proto {
        case "udp":
            s.udpServer = &dns.Server{
                Addr:    s.address,
                Net:     "udp",
                Handler: s.handler,
                UDPSize: 4096,  // EDNS0
                NotifyStartedFunc: func() {
                    s.logger.ServerStarted("udp", s.address)
                    readyChan <- struct{}{}
                },
            }
            go s.udpServer.ListenAndServe()
        case "tcp":
            // Similar for TCP...
        }
    }
}
```

---

## Why Both UDP and TCP?

| UDP | TCP |
|-----|-----|
| Fast, low overhead | Reliable, ordered |
| 512 byte limit* | No size limit |
| Most queries | Large responses |
| Connectionless | Connection-oriented |

*EDNS0 extends to 4096 bytes

---

## Graceful Shutdown

```go
func (s *Server) Shutdown(ctx context.Context) error {
    if s.udpServer != nil {
        s.logger.ServerShutdown("udp")
        s.udpServer.ShutdownContext(ctx)
    }
    if s.tcpServer != nil {
        s.logger.ServerShutdown("tcp")
        s.tcpServer.ShutdownContext(ctx)
    }
    return nil
}
```

**No dropped connections!**

---

## NotifyStartedFunc Pattern

```go
NotifyStartedFunc: func() {
    s.logger.ServerStarted("udp", s.address)
    readyChan <- struct{}{}
},
```

- Called **after** successful bind
- Prevents race conditions
- Know exactly when server is ready
