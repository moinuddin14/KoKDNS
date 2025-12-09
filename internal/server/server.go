package server

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/miekg/dns"
	"github.com/moinuddin14/kokdns/internal/logging"
)

// Server wraps DNS servers for UDP and TCP.
type Server struct {
	udpServer *dns.Server
	tcpServer *dns.Server
	handler   dns.Handler
	address   string
	logger    *logging.Logger
	started   bool
	mu        sync.Mutex
}

// New creates a new DNS server.
func New(address string, handler dns.Handler, logger *logging.Logger) *Server {
	return &Server{
		address: address,
		handler: handler,
		logger:  logger,
	}
}

// Start starts the DNS server on the specified protocols.
func (s *Server) Start(protocols []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.started {
		return fmt.Errorf("server already started")
	}

	errChan := make(chan error, len(protocols))
	readyChan := make(chan struct{}, len(protocols))
	expectedReady := 0

	for _, proto := range protocols {
		switch proto {
		case "udp":
			expectedReady++
			s.udpServer = &dns.Server{
				Addr:    s.address,
				Net:     "udp",
				Handler: s.handler,
				UDPSize: 4096,
				NotifyStartedFunc: func() {
					s.logger.ServerStarted("udp", s.address)
					readyChan <- struct{}{}
				},
			}
			go func() {
				if err := s.udpServer.ListenAndServe(); err != nil {
					errChan <- fmt.Errorf("UDP server error: %w", err)
				}
			}()

		case "tcp":
			expectedReady++
			s.tcpServer = &dns.Server{
				Addr:    s.address,
				Net:     "tcp",
				Handler: s.handler,
				NotifyStartedFunc: func() {
					s.logger.ServerStarted("tcp", s.address)
					readyChan <- struct{}{}
				},
			}
			go func() {
				if err := s.tcpServer.ListenAndServe(); err != nil {
					errChan <- fmt.Errorf("TCP server error: %w", err)
				}
			}()

		default:
			return fmt.Errorf("unknown protocol: %s", proto)
		}
	}

	// Wait for all servers to be ready or for an error
	readyCount := 0
	timeout := time.After(5 * time.Second)
	for readyCount < expectedReady {
		select {
		case err := <-errChan:
			return err
		case <-readyChan:
			readyCount++
		case <-timeout:
			return fmt.Errorf("timeout waiting for servers to start")
		}
	}

	s.started = true
	return nil
}

// Shutdown gracefully shuts down the server.
func (s *Server) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.started {
		return nil
	}

	var errs []error

	if s.udpServer != nil {
		s.logger.ServerShutdown("udp")
		if err := s.udpServer.ShutdownContext(ctx); err != nil {
			errs = append(errs, fmt.Errorf("UDP shutdown: %w", err))
		}
	}

	if s.tcpServer != nil {
		s.logger.ServerShutdown("tcp")
		if err := s.tcpServer.ShutdownContext(ctx); err != nil {
			errs = append(errs, fmt.Errorf("TCP shutdown: %w", err))
		}
	}

	s.started = false

	if len(errs) > 0 {
		return fmt.Errorf("shutdown errors: %v", errs)
	}

	return nil
}

// Address returns the server's listen address.
func (s *Server) Address() string {
	return s.address
}

// IsRunning returns true if the server is currently running.
func (s *Server) IsRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.started
}
