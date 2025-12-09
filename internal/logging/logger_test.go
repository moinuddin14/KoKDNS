package logging

import (
	"bytes"
	"strings"
	"testing"
)

func TestNewLogger(t *testing.T) {
	var buf bytes.Buffer
	logger := New(Options{
		Level:  "debug",
		Format: "text",
		Output: &buf,
	})

	logger.Info("test message", "key", "value")

	output := buf.String()
	if !strings.Contains(output, "test message") {
		t.Errorf("expected 'test message' in output, got: %s", output)
	}
	if !strings.Contains(output, "key=value") {
		t.Errorf("expected 'key=value' in output, got: %s", output)
	}
}

func TestNewLoggerJSON(t *testing.T) {
	var buf bytes.Buffer
	logger := New(Options{
		Level:  "info",
		Format: "json",
		Output: &buf,
	})

	logger.Info("json test")

	output := buf.String()
	if !strings.Contains(output, `"msg":"json test"`) {
		t.Errorf("expected JSON format, got: %s", output)
	}
}

func TestLogLevelFiltering(t *testing.T) {
	var buf bytes.Buffer
	logger := New(Options{
		Level:  "warn",
		Format: "text",
		Output: &buf,
	})

	// Debug and Info should be filtered
	logger.Debug("debug message")
	logger.Info("info message")
	logger.Warn("warn message")

	output := buf.String()
	if strings.Contains(output, "debug message") {
		t.Error("debug message should be filtered")
	}
	if strings.Contains(output, "info message") {
		t.Error("info message should be filtered")
	}
	if !strings.Contains(output, "warn message") {
		t.Error("warn message should be present")
	}
}

func TestParseLevel(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"debug", "DEBUG"},
		{"DEBUG", "DEBUG"},
		{"info", "INFO"},
		{"INFO", "INFO"},
		{"warn", "WARN"},
		{"warning", "WARN"},
		{"error", "ERROR"},
		{"invalid", "INFO"}, // default
		{"", "INFO"},        // default
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			level := parseLevel(tt.input)
			if level.String() != tt.expected {
				t.Errorf("parseLevel(%q) = %s, want %s", tt.input, level.String(), tt.expected)
			}
		})
	}
}

func TestDNSHelperMethods(t *testing.T) {
	var buf bytes.Buffer
	logger := New(Options{
		Level:  "debug",
		Format: "text",
		Output: &buf,
	})

	logger.QueryReceived("A", "example.com.", "127.0.0.1:5353")
	logger.CacheHit("A", "example.com.")
	logger.CacheMiss("AAAA", "example.com.")
	logger.QueryForwarded("example.com.", "8.8.8.8:53", 42)
	logger.ServerStarted("udp", "0.0.0.0:15353")
	logger.ServerShutdown("udp")

	output := buf.String()

	expectedPhrases := []string{
		"query received",
		"cache hit",
		"cache miss",
		"query forwarded",
		"server started",
		"server shutdown",
	}

	for _, phrase := range expectedPhrases {
		if !strings.Contains(output, phrase) {
			t.Errorf("expected %q in output", phrase)
		}
	}
}
