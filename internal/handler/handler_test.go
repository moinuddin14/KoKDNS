package handler

import (
	"net"
	"testing"
	"time"

	"github.com/miekg/dns"
	"github.com/moinuddin14/kokdns/internal/cache"
	"github.com/moinuddin14/kokdns/internal/logging"
)

func TestNewHandler(t *testing.T) {
	c := cache.New(100, true)
	logger := logging.New(logging.Options{Level: "info", Format: "text"})

	// NewHandler should not panic with nil upstream (we can't easily create one without servers)
	h := NewHandler(c, nil, logger, 5*time.Minute)

	if h == nil {
		t.Fatal("expected non-nil handler")
	}
	if h.cache != c {
		t.Error("cache not set correctly")
	}
	if h.logger != logger {
		t.Error("logger not set correctly")
	}
	if h.defaultTTL != 5*time.Minute {
		t.Error("defaultTTL not set correctly")
	}
}

func TestServeDNS_EmptyQuestion(t *testing.T) {
	c := cache.New(100, true)
	logger := logging.New(logging.Options{Level: "error", Format: "text"})
	h := NewHandler(c, nil, logger, 5*time.Minute)

	// Create a request with no questions
	req := new(dns.Msg)
	req.SetQuestion("", dns.TypeA) // This sets a question
	req.Question = nil             // Remove it to test empty case

	w := &mockResponseWriter{}
	h.ServeDNS(w, req)

	if w.msg == nil {
		t.Fatal("expected response message")
	}
	if w.msg.Rcode != dns.RcodeFormatError {
		t.Errorf("expected FORMERR, got %d", w.msg.Rcode)
	}
}

// mockResponseWriter implements dns.ResponseWriter for testing
type mockResponseWriter struct {
	msg *dns.Msg
}

func (m *mockResponseWriter) LocalAddr() net.Addr {
	return &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 15353}
}

func (m *mockResponseWriter) RemoteAddr() net.Addr {
	return &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 12345}
}

func (m *mockResponseWriter) WriteMsg(msg *dns.Msg) error {
	m.msg = msg
	return nil
}

func (m *mockResponseWriter) Write([]byte) (int, error) { return 0, nil }
func (m *mockResponseWriter) Close() error              { return nil }
func (m *mockResponseWriter) TsigStatus() error         { return nil }
func (m *mockResponseWriter) TsigTimersOnly(bool)       {}
func (m *mockResponseWriter) Hijack()                   {}
