package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/moinuddin14/kokdns/internal/cache"
	"github.com/moinuddin14/kokdns/internal/config"
	"github.com/moinuddin14/kokdns/internal/handler"
	"github.com/moinuddin14/kokdns/internal/logging"
	"github.com/moinuddin14/kokdns/internal/resolver"
	"github.com/moinuddin14/kokdns/internal/server"
)

var (
	version = "dev"
	commit  = "unknown"
)

func main() {
	configPath := flag.String("config", "", "Path to configuration file")
	listenPort := flag.Int("port", 0, "Override listen port")
	verbose := flag.Bool("verbose", false, "Enable verbose (debug) logging")
	showVersion := flag.Bool("version", false, "Show version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("kokdns %s (commit: %s)\n", version, commit)
		os.Exit(0)
	}

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	// Apply CLI overrides
	if *listenPort > 0 {
		cfg.Listen.Port = *listenPort
	}
	if *verbose {
		cfg.Logging.Level = "debug"
	}

	// Initialize logger
	logger := logging.New(logging.Options{
		Level:  cfg.Logging.Level,
		Format: cfg.Logging.Format,
	})

	logger.Info("starting kokdns",
		"version", version,
		"address", cfg.ListenAddr(),
		"protocols", cfg.Listen.Protocols,
	)

	// Initialize cache
	dnsCache := cache.New(cfg.Cache.MaxEntries, cfg.Cache.Enabled)
	logger.Info("cache initialized",
		"enabled", cfg.Cache.Enabled,
		"max_entries", cfg.Cache.MaxEntries,
	)

	// Initialize upstream resolver
	upstream, err := resolver.NewUpstream(cfg.Upstream.Servers, cfg.Upstream.Timeout, logger)
	if err != nil {
		logger.Error("failed to initialize upstream resolver", "error", err)
		os.Exit(1)
	}
	logger.Info("upstream resolver initialized",
		"servers", cfg.Upstream.Servers,
		"timeout", cfg.Upstream.Timeout,
	)

	// Initialize handler
	h := handler.NewHandler(dnsCache, upstream, logger, cfg.Cache.DefaultTTL)

	// Initialize and start server
	srv := server.New(cfg.ListenAddr(), h, logger)
	if err := srv.Start(cfg.Listen.Protocols); err != nil {
		logger.Error("failed to start server", "error", err)
		os.Exit(1)
	}

	// Wait for shutdown signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	sig := <-sigChan
	logger.Info("received shutdown signal", "signal", sig.String())

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("shutdown error", "error", err)
		os.Exit(1)
	}

	logger.Info("server stopped gracefully")
}
