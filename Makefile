# ==============================================================================
# DBExplorer Makefile
# ==============================================================================
#
# This Makefile provides convenient commands for building, testing, and
# installing DBExplorer.
#
# Usage:
#   make build      - Build the binary
#   make install    - Install to /usr/local/bin
#   make test       - Run all tests
#   make clean      - Remove build artifacts
#   make help       - Show this help
#
# ==============================================================================

# ------------------------------------------------------------------------------
# Variables
# ------------------------------------------------------------------------------

# Binary name
BINARY := dbexplorer

# Version (can be overridden: make build VERSION=1.0.0)
VERSION := 1.0.0

# Build output directory
BUILD_DIR := bin

# Go build flags
# -ldflags: Pass variables to the linker
#   -X main.Version: Set the Version variable in main package
LDFLAGS := -ldflags "-X main.Version=$(VERSION)"

# Installation directory
INSTALL_DIR := /usr/local/bin

# Go source files (for dependency tracking)
GO_FILES := $(shell find . -name '*.go' -type f)

# ------------------------------------------------------------------------------
# Default target
# ------------------------------------------------------------------------------

.DEFAULT_GOAL := help

# ------------------------------------------------------------------------------
# Phony targets (not actual files)
# ------------------------------------------------------------------------------

.PHONY: build install clean test help run lint fmt vet build-all

# ------------------------------------------------------------------------------
# Build
# ------------------------------------------------------------------------------

# build: Compile the binary for the current platform
#
# Output: bin/dbexplorer
#
# Example:
#   make build
#   make build VERSION=2.0.0
build: $(BUILD_DIR)/$(BINARY)

$(BUILD_DIR)/$(BINARY): $(GO_FILES)
	@echo "Building $(BINARY) version $(VERSION)..."
	@mkdir -p $(BUILD_DIR)
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY) ./cmd/dbexplorer
	@echo "Done: $(BUILD_DIR)/$(BINARY)"

# ------------------------------------------------------------------------------
# Install
# ------------------------------------------------------------------------------

# install: Build and copy binary to /usr/local/bin
#
# Requires sudo for system-wide installation.
#
# Example:
#   sudo make install
install: build
	@echo "Installing $(BINARY) to $(INSTALL_DIR)..."
	cp $(BUILD_DIR)/$(BINARY) $(INSTALL_DIR)/
	@echo "Done: $(INSTALL_DIR)/$(BINARY)"
	@echo ""
	@echo "Verify installation:"
	@echo "  $(BINARY) --version"

# ------------------------------------------------------------------------------
# Clean
# ------------------------------------------------------------------------------

# clean: Remove all build artifacts
#
# Example:
#   make clean
clean:
	@echo "Cleaning build artifacts..."
	rm -rf $(BUILD_DIR)
	@echo "Done"

# ------------------------------------------------------------------------------
# Test
# ------------------------------------------------------------------------------

# test: Run all tests with verbose output
#
# Example:
#   make test
test:
	@echo "Running tests..."
	go test -v ./...

# test-coverage: Run tests with coverage report
test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# ------------------------------------------------------------------------------
# Code Quality
# ------------------------------------------------------------------------------

# fmt: Format all Go source files
fmt:
	@echo "Formatting code..."
	go fmt ./...

# vet: Run Go vet for static analysis
vet:
	@echo "Running go vet..."
	go vet ./...

# lint: Run all code quality checks
lint: fmt vet
	@echo "Code quality checks complete"

# ------------------------------------------------------------------------------
# Cross-compilation
# ------------------------------------------------------------------------------

# build-all: Build for multiple platforms
#
# Creates binaries for:
#   - Linux (amd64, arm64)
#   - macOS (amd64, arm64)
#   - Windows (amd64)
#
# Example:
#   make build-all
build-all:
	@echo "Building for multiple platforms..."
	@mkdir -p $(BUILD_DIR)

	@echo "  Linux amd64..."
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY)-linux-amd64 ./cmd/dbexplorer

	@echo "  Linux arm64..."
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY)-linux-arm64 ./cmd/dbexplorer

	@echo "  macOS amd64..."
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY)-darwin-amd64 ./cmd/dbexplorer

	@echo "  macOS arm64..."
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY)-darwin-arm64 ./cmd/dbexplorer

	@echo "  Windows amd64..."
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY)-windows-amd64.exe ./cmd/dbexplorer

	@echo "Done. Binaries in $(BUILD_DIR)/"
	@ls -la $(BUILD_DIR)/

# ------------------------------------------------------------------------------
# Development helpers
# ------------------------------------------------------------------------------

# run: Build and run with sample arguments (for testing during development)
#
# Example:
#   make run ARGS="--help"
#   make run ARGS="-c example.yml --tables"
run: build
	$(BUILD_DIR)/$(BINARY) $(ARGS)

# deps: Download and verify dependencies
deps:
	@echo "Downloading dependencies..."
	go mod download
	go mod verify
	@echo "Done"

# ------------------------------------------------------------------------------
# Help
# ------------------------------------------------------------------------------

# help: Show available make targets
help:
	@echo ""
	@echo "DBExplorer Makefile"
	@echo "==================="
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@echo "Build targets:"
	@echo "  build        Build the binary (bin/$(BINARY))"
	@echo "  build-all    Build for Linux, macOS, Windows"
	@echo "  install      Install to $(INSTALL_DIR) (requires sudo)"
	@echo "  clean        Remove build artifacts"
	@echo ""
	@echo "Test targets:"
	@echo "  test         Run all tests"
	@echo "  test-coverage Run tests with coverage report"
	@echo ""
	@echo "Code quality:"
	@echo "  fmt          Format all Go files"
	@echo "  vet          Run static analysis"
	@echo "  lint         Run all quality checks"
	@echo ""
	@echo "Development:"
	@echo "  run          Build and run (use ARGS=\"...\")"
	@echo "  deps         Download dependencies"
	@echo ""
	@echo "Variables:"
	@echo "  VERSION      Set version (default: $(VERSION))"
	@echo "  ARGS         Arguments for 'make run'"
	@echo ""
	@echo "Examples:"
	@echo "  make build VERSION=1.0.0"
	@echo "  make run ARGS=\"--help\""
	@echo "  sudo make install"
	@echo ""
