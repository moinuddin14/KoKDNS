package server

import (
	"context"
	"testing"
	"time"

	"github.com/miekg/dns"
	"github.com/moinuddin14/kokdns/internal/logging"
)

func TestNew(t *testing.T) {
	logger := logging.New(logging.Options{Level: "error", Format: "text"})
	handler := dns.HandlerFunc(func(w dns.ResponseWriter, r *dns.Msg) {})

	s := New("127.0.0.1:15353", handler, logger)

	if s == nil {
		t.Fatal("expected non-nil server")
	}
	if s.Address() != "127.0.0.1:15353" {
		t.Errorf("Address() = %s, want 127.0.0.1:15353", s.Address())
	}
	if s.IsRunning() {
		t.Error("server should not be running before Start()")
	}
}

func TestServerStartStop(t *testing.T) {
	logger := logging.New(logging.Options{Level: "error", Format: "text"})
	handler := dns.HandlerFunc(func(w dns.ResponseWriter, r *dns.Msg) {
		m := new(dns.Msg)
		m.SetReply(r)
		w.WriteMsg(m)
	})

	// Use a random high port to avoid conflicts
	s := New("127.0.0.1:0", handler, logger)

	// Start with UDP only for simplicity
	err := s.Start([]string{"udp"})
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}

	if !s.IsRunning() {
		t.Error("server should be running after Start()")
	}

	// Try starting again - should error
	err = s.Start([]string{"udp"})
	if err == nil {
		t.Error("expected error when starting already started server")
	}

	// Shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = s.Shutdown(ctx)
	if err != nil {
		t.Errorf("Shutdown() error = %v", err)
	}

	if s.IsRunning() {
		t.Error("server should not be running after Shutdown()")
	}
}

func TestServerInvalidProtocol(t *testing.T) {
	logger := logging.New(logging.Options{Level: "error", Format: "text"})
	handler := dns.HandlerFunc(func(w dns.ResponseWriter, r *dns.Msg) {})

	s := New("127.0.0.1:0", handler, logger)

	err := s.Start([]string{"invalid"})
	if err == nil {
		t.Error("expected error for invalid protocol")
	}
}

func TestServerShutdownNotStarted(t *testing.T) {
	logger := logging.New(logging.Options{Level: "error", Format: "text"})
	handler := dns.HandlerFunc(func(w dns.ResponseWriter, r *dns.Msg) {})

	s := New("127.0.0.1:0", handler, logger)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Shutdown on non-started server should not error
	err := s.Shutdown(ctx)
	if err != nil {
		t.Errorf("Shutdown() on non-started server error = %v", err)
	}
}
