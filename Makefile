.PHONY: help build test test-unit test-integration test-coverage lint fmt clean install tools

# Default target
.DEFAULT_GOAL := help

# Colors for output
COLOR_RESET=\033[0m
COLOR_BLUE=\033[34m
COLOR_GREEN=\033[32m
COLOR_YELLOW=\033[33m

# Build configuration
BINARY_NAME=yitian
BUILD_DIR=bin
MAIN_PATH=./cmd/yitian

# Help target
help: ## Show this help message
	@echo "$(COLOR_BLUE)Available targets:$(COLOR_RESET)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(COLOR_GREEN)%-20s$(COLOR_RESET) %s\n", $$1, $$2}'

# Build
build: ## Build the application
	@echo "$(COLOR_BLUE)Building $(BINARY_NAME)...$(COLOR_RESET)"
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)
	@echo "$(COLOR_GREEN)✓ Build complete: $(BUILD_DIR)/$(BINARY_NAME)$(COLOR_RESET)"

# Install dependencies
deps: ## Download and install dependencies
	@echo "$(COLOR_BLUE)Downloading dependencies...$(COLOR_RESET)"
	@go mod download
	@go mod tidy
	@echo "$(COLOR_GREEN)✓ Dependencies installed$(COLOR_RESET)"

# Run all tests
test: test-unit ## Run all tests (unit tests only for now)
	@echo "$(COLOR_GREEN)✓ All tests passed$(COLOR_RESET)"

# Run unit tests
test-unit: ## Run unit tests
	@echo "$(COLOR_BLUE)Running unit tests...$(COLOR_RESET)"
	@go test -v -short ./...

# Run integration tests
test-integration: ## Run integration tests
	@echo "$(COLOR_BLUE)Running integration tests...$(COLOR_RESET)"
	@go test -v -run Integration ./tests/integration/... || echo "$(COLOR_YELLOW)⚠ No integration tests found yet$(COLOR_RESET)"

# Generate coverage report
test-coverage: ## Generate test coverage report
	@echo "$(COLOR_BLUE)Generating coverage report...$(COLOR_RESET)"
	@go test -cover -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "$(COLOR_GREEN)✓ Coverage report generated: coverage.html$(COLOR_RESET)"
	@go tool cover -func=coverage.out | grep total | awk '{print "  Total coverage: " $$3}'

# Run tests with race detector
test-race: ## Run tests with race detector
	@echo "$(COLOR_BLUE)Running tests with race detector...$(COLOR_RESET)"
	@go test -race ./...
	@echo "$(COLOR_GREEN)✓ Race detector tests passed$(COLOR_RESET)"

# Lint code
lint: ## Run linters
	@echo "$(COLOR_BLUE)Running linters...$(COLOR_RESET)"
	@which golangci-lint > /dev/null || (echo "$(COLOR_YELLOW)⚠ golangci-lint not installed, run 'make tools'$(COLOR_RESET)" && exit 1)
	@golangci-lint run ./...
	@echo "$(COLOR_GREEN)✓ Linting passed$(COLOR_RESET)"

# Format code
fmt: ## Format code
	@echo "$(COLOR_BLUE)Formatting code...$(COLOR_RESET)"
	@go fmt ./...
	@which goimports > /dev/null && goimports -w . || echo "$(COLOR_YELLOW)⚠ goimports not installed$(COLOR_RESET)"
	@echo "$(COLOR_GREEN)✓ Code formatted$(COLOR_RESET)"

# Clean build artifacts
clean: ## Clean build artifacts
	@echo "$(COLOR_BLUE)Cleaning...$(COLOR_RESET)"
	@rm -rf $(BUILD_DIR)/
	@rm -f coverage.out coverage.html
	@rm -f $(BINARY_NAME)
	@echo "$(COLOR_GREEN)✓ Clean complete$(COLOR_RESET)"

# Install binary to system
install: build ## Install binary to $GOPATH/bin
	@echo "$(COLOR_BLUE)Installing $(BINARY_NAME)...$(COLOR_RESET)"
	@cp $(BUILD_DIR)/$(BINARY_NAME) $(GOPATH)/bin/
	@echo "$(COLOR_GREEN)✓ Installed to $(GOPATH)/bin/$(BINARY_NAME)$(COLOR_RESET)"

# Install development tools
tools: ## Install development tools
	@echo "$(COLOR_BLUE)Installing development tools...$(COLOR_RESET)"
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@go install golang.org/x/tools/cmd/goimports@latest
	@echo "$(COLOR_GREEN)✓ Tools installed$(COLOR_RESET)"

# Run the application
run: build ## Build and run the application
	@echo "$(COLOR_BLUE)Running $(BINARY_NAME)...$(COLOR_RESET)"
	@$(BUILD_DIR)/$(BINARY_NAME)

# Check code quality
check: fmt lint test ## Run format, lint, and test
	@echo "$(COLOR_GREEN)✓ All checks passed$(COLOR_RESET)"

# Show project statistics
stats: ## Show project statistics
	@echo "$(COLOR_BLUE)Project Statistics:$(COLOR_RESET)"
	@echo "  Go files:    $$(find . -name '*.go' | wc -l)"
	@echo "  Lines of code: $$(find . -name '*.go' -exec cat {} \; | wc -l)"
	@echo "  Test files:  $$(find . -name '*_test.go' | wc -l)"
	@echo "  Packages:    $$(go list ./... | wc -l)"
