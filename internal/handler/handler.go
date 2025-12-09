package handler

import (
	"context"
	"time"

	"github.com/miekg/dns"
	"github.com/moinuddin14/kokdns/internal/cache"
	"github.com/moinuddin14/kokdns/internal/logging"
	"github.com/moinuddin14/kokdns/internal/resolver"
)

// Handler processes incoming DNS queries.
type Handler struct {
	cache      *cache.Cache
	upstream   *resolver.Upstream
	logger     *logging.Logger
	defaultTTL time.Duration
}

// NewHandler creates a new DNS query handler.
func NewHandler(c *cache.Cache, upstream *resolver.Upstream, logger *logging.Logger, defaultTTL time.Duration) *Handler {
	return &Handler{
		cache:      c,
		upstream:   upstream,
		logger:     logger,
		defaultTTL: defaultTTL,
	}
}

// ServeDNS implements the dns.Handler interface.
func (h *Handler) ServeDNS(w dns.ResponseWriter, r *dns.Msg) {
	if len(r.Question) == 0 {
		h.sendError(w, r, dns.RcodeFormatError)
		return
	}

	q := r.Question[0]
	clientAddr := w.RemoteAddr().String()

	h.logger.QueryReceived(dns.TypeToString[q.Qtype], q.Name, clientAddr)

	// Check cache first
	if cached := h.cache.Get(q); cached != nil {
		h.logger.CacheHit(dns.TypeToString[q.Qtype], q.Name)
		h.sendResponse(w, r, cached)
		return
	}

	h.logger.CacheMiss(dns.TypeToString[q.Qtype], q.Name)

	// Forward to upstream
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := h.upstream.Resolve(ctx, r)
	if err != nil {
		h.logger.Error("upstream resolution failed",
			"query", q.Name,
			"error", err.Error(),
		)
		h.sendError(w, r, dns.RcodeServerFailure)
		return
	}

	// Cache the response
	h.cache.Set(q, resp, h.defaultTTL)

	h.sendResponse(w, r, resp)
}

// sendResponse sends a DNS response to the client.
func (h *Handler) sendResponse(w dns.ResponseWriter, req, resp *dns.Msg) {
	reply := resp.Copy()
	reply.SetReply(req)
	reply.Compress = true

	// Copy the answers from the cached/upstream response
	reply.Answer = resp.Answer
	reply.Ns = resp.Ns
	reply.Extra = resp.Extra
	reply.Rcode = resp.Rcode

	// Handle EDNS0
	if opt := req.IsEdns0(); opt != nil {
		if respOpt := reply.IsEdns0(); respOpt == nil {
			reply.SetEdns0(opt.UDPSize(), opt.Do())
		}
	}

	if err := w.WriteMsg(reply); err != nil {
		h.logger.Error("failed to write response",
			"error", err.Error(),
		)
	}
}

// sendError sends a DNS error response.
func (h *Handler) sendError(w dns.ResponseWriter, req *dns.Msg, rcode int) {
	resp := new(dns.Msg)
	resp.SetRcode(req, rcode)

	if err := w.WriteMsg(resp); err != nil {
		h.logger.Error("failed to write error response",
			"error", err.Error(),
		)
	}
}
