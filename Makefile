.PHONY: build build-all run test lint clean

# Build variables
BINARY_NAME := kokdns
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
LDFLAGS := -ldflags "-X main.version=$(VERSION) -X main.commit=$(COMMIT)"

# Output directory
DIST_DIR := dist

# Default target
all: build

# Build for current platform
build:
	go build $(LDFLAGS) -o $(BINARY_NAME) ./cmd/kokdns

# Build for all platforms
build-all: clean
	@mkdir -p $(DIST_DIR)
	# macOS (arm64 - Apple Silicon)
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-darwin-arm64 ./cmd/kokdns
	# macOS (amd64 - Intel)
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-darwin-amd64 ./cmd/kokdns
	# Linux (amd64)
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-linux-amd64 ./cmd/kokdns
	# Linux (arm64)
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-linux-arm64 ./cmd/kokdns
	# Windows (amd64)
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-windows-amd64.exe ./cmd/kokdns
	# Windows (arm64)
	GOOS=windows GOARCH=arm64 go build $(LDFLAGS) -o $(DIST_DIR)/$(BINARY_NAME)-windows-arm64.exe ./cmd/kokdns
	@echo "Built binaries:"
	@ls -la $(DIST_DIR)/

# Run the server
run: build
	./$(BINARY_NAME) --config configs/kokdns.yaml

# Run with verbose logging
run-verbose: build
	./$(BINARY_NAME) --config configs/kokdns.yaml --verbose

# Run tests
test:
	go test -v -race ./...

# Run tests with coverage
test-coverage:
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# Run linter (requires golangci-lint)
lint:
	golangci-lint run ./...

# Format code
fmt:
	go fmt ./...

# Tidy dependencies
tidy:
	go mod tidy

# Clean build artifacts
clean:
	rm -f $(BINARY_NAME)
	rm -rf $(DIST_DIR)
	rm -f coverage.out coverage.html

# Install locally
install: build
	cp $(BINARY_NAME) /usr/local/bin/

# Show help
help:
	@echo "Available targets:"
	@echo "  build        - Build for current platform"
	@echo "  build-all    - Build for all platforms (macOS, Linux, Windows)"
	@echo "  run          - Build and run the server"
	@echo "  run-verbose  - Build and run with debug logging"
	@echo "  test         - Run tests"
	@echo "  test-coverage- Run tests with coverage report"
	@echo "  lint         - Run golangci-lint"
	@echo "  fmt          - Format code"
	@echo "  tidy         - Tidy go.mod"
	@echo "  clean        - Remove build artifacts"
	@echo "  install      - Install binary to /usr/local/bin"
