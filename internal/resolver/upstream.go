package resolver

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"github.com/miekg/dns"
	"github.com/moinuddin14/kokdns/internal/logging"
)

var (
	// ErrNoUpstreams is returned when no upstream servers are configured.
	ErrNoUpstreams = errors.New("no upstream servers configured")

	// ErrAllUpstreamsFailed is returned when all upstream servers fail.
	ErrAllUpstreamsFailed = errors.New("all upstream servers failed")
)

// Upstream handles forwarding DNS queries to upstream resolvers.
type Upstream struct {
	servers   []string
	timeout   time.Duration
	client    *dns.Client
	tcpClient *dns.Client
	current   uint64 // for round-robin
	logger    *logging.Logger
}

// NewUpstream creates a new Upstream resolver.
func NewUpstream(servers []string, timeout time.Duration, logger *logging.Logger) (*Upstream, error) {
	if len(servers) == 0 {
		return nil, ErrNoUpstreams
	}

	return &Upstream{
		servers: servers,
		timeout: timeout,
		client: &dns.Client{
			Net:     "udp",
			Timeout: timeout,
		},
		tcpClient: &dns.Client{
			Net:     "tcp",
			Timeout: timeout,
		},
		logger: logger,
	}, nil
}

// Resolve forwards a DNS query to upstream servers.
// It uses round-robin with failover and TCP fallback for truncated responses.
func (u *Upstream) Resolve(ctx context.Context, req *dns.Msg) (*dns.Msg, error) {
	if len(u.servers) == 0 {
		return nil, ErrNoUpstreams
	}

	// Round-robin selection
	start := atomic.AddUint64(&u.current, 1) - 1

	var lastErr error
	for i := 0; i < len(u.servers); i++ {
		idx := int((start + uint64(i)) % uint64(len(u.servers)))
		server := u.servers[idx]

		resp, err := u.resolveWithServer(ctx, req, server)
		if err != nil {
			lastErr = err
			u.logger.UpstreamError(server, err)
			continue
		}

		return resp, nil
	}

	return nil, errors.Join(ErrAllUpstreamsFailed, lastErr)
}

// resolveWithServer attempts to resolve a query using a specific server.
func (u *Upstream) resolveWithServer(ctx context.Context, req *dns.Msg, server string) (*dns.Msg, error) {
	start := time.Now()

	// Try UDP first
	resp, _, err := u.client.ExchangeContext(ctx, req, server)
	if err != nil {
		return nil, err
	}

	// TCP fallback if truncated
	if resp.Truncated {
		resp, _, err = u.tcpClient.ExchangeContext(ctx, req, server)
		if err != nil {
			return nil, err
		}
	}

	duration := time.Since(start).Milliseconds()
	if len(req.Question) > 0 {
		u.logger.QueryForwarded(req.Question[0].Name, server, duration)
	}

	return resp, nil
}

// Servers returns the list of configured upstream servers.
func (u *Upstream) Servers() []string {
	return u.servers
}
