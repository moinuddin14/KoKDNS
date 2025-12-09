package logging

import (
	"io"
	"log/slog"
	"os"
	"strings"
)

// Logger wraps slog.Logger with DNS-specific helpers.
type Logger struct {
	*slog.Logger
}

// Options configures the logger.
type Options struct {
	Level  string
	Format string
	Output io.Writer
}

// New creates a new Logger with the specified options.
func New(opts Options) *Logger {
	if opts.Output == nil {
		opts.Output = os.Stdout
	}

	level := parseLevel(opts.Level)

	var handler slog.Handler
	handlerOpts := &slog.HandlerOptions{
		Level: level,
	}

	switch strings.ToLower(opts.Format) {
	case "json":
		handler = slog.NewJSONHandler(opts.Output, handlerOpts)
	default:
		handler = slog.NewTextHandler(opts.Output, handlerOpts)
	}

	return &Logger{
		Logger: slog.New(handler),
	}
}

// parseLevel converts a string level to slog.Level.
func parseLevel(level string) slog.Level {
	switch strings.ToLower(level) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// QueryReceived logs an incoming DNS query.
func (l *Logger) QueryReceived(qtype, qname, client string) {
	l.Debug("query received",
		slog.String("type", qtype),
		slog.String("name", qname),
		slog.String("client", client),
	)
}

// QueryForwarded logs a forwarded query.
func (l *Logger) QueryForwarded(qname, upstream string, durationMs int64) {
	l.Debug("query forwarded",
		slog.String("name", qname),
		slog.String("upstream", upstream),
		slog.Int64("duration_ms", durationMs),
	)
}

// CacheHit logs a cache hit.
func (l *Logger) CacheHit(qtype, qname string) {
	l.Debug("cache hit",
		slog.String("type", qtype),
		slog.String("name", qname),
	)
}

// CacheMiss logs a cache miss.
func (l *Logger) CacheMiss(qtype, qname string) {
	l.Debug("cache miss",
		slog.String("type", qtype),
		slog.String("name", qname),
	)
}

// ServerStarted logs server startup.
func (l *Logger) ServerStarted(protocol, address string) {
	l.Info("server started",
		slog.String("protocol", protocol),
		slog.String("address", address),
	)
}

// ServerShutdown logs server shutdown.
func (l *Logger) ServerShutdown(protocol string) {
	l.Info("server shutdown",
		slog.String("protocol", protocol),
	)
}

// UpstreamError logs an upstream resolution error.
func (l *Logger) UpstreamError(upstream string, err error) {
	l.Warn("upstream error",
		slog.String("upstream", upstream),
		slog.String("error", err.Error()),
	)
}
