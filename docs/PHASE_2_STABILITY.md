# 第二阶段：完善稳定性与测试

> **目标**: 提升系统稳定性和可靠性，建立完整的测试体系
> **时间**: 2-3周
> **优先级**: P1 (High)

---

## 📋 目录

1. [阶段概述](#阶段概述)
2. [错误处理系统](#错误处理系统)
3. [结构化日志](#结构化日志)
4. [测试框架](#测试框架)
5. [CI/CD集成](#cicd集成)
6. [实施清单](#实施清单)

---

## 阶段概述

### 当前状态
- ✅ 核心功能完整
- ✅ 工具调用系统可用
- ⚠️ 错误处理不统一
- ❌ 无日志系统
- ❌ 测试覆盖率 0%

### 目标状态
- ✅ 统一的错误处理
- ✅ 结构化日志系统
- ✅ 80%+ 测试覆盖率
- ✅ CI/CD pipeline
- ✅ 生产就绪

---

## 错误处理系统

### 1. 自定义错误类型

**文件**: `internal/errors/errors.go`

```go
package errors

import (
	"errors"
	"fmt"
)

// ErrorType represents the category of error
type ErrorType string

const (
	ErrorTypeAPI          ErrorType = "api_error"
	ErrorTypeAuth         ErrorType = "auth_error"
	ErrorTypeRateLimit    ErrorType = "rate_limit_error"
	ErrorTypeValidation   ErrorType = "validation_error"
	ErrorTypeFileOps      ErrorType = "file_ops_error"
	ErrorTypeExecution    ErrorType = "execution_error"
	ErrorTypeTimeout      ErrorType = "timeout_error"
	ErrorTypeNotFound     ErrorType = "not_found_error"
	ErrorTypePermission   ErrorType = "permission_error"
)

// YitianError is a custom error type with additional context
type YitianError struct {
	Type       ErrorType
	Message    string
	Underlying error
	Retryable  bool
	Context    map[string]interface{}
}

func (e *YitianError) Error() string {
	if e.Underlying != nil {
		return fmt.Sprintf("%s: %s: %v", e.Type, e.Message, e.Underlying)
	}
	return fmt.Sprintf("%s: %s", e.Type, e.Message)
}

func (e *YitianError) Unwrap() error {
	return e.Underlying
}

// WithContext adds context to the error
func (e *YitianError) WithContext(key string, value interface{}) *YitianError {
	if e.Context == nil {
		e.Context = make(map[string]interface{})
	}
	e.Context[key] = value
	return e
}

// Constructor functions
func NewAPIError(msg string, err error) *YitianError {
	return &YitianError{
		Type:       ErrorTypeAPI,
		Message:    msg,
		Underlying: err,
		Retryable:  true,
	}
}

func NewAuthError(msg string) *YitianError {
	return &YitianError{
		Type:      ErrorTypeAuth,
		Message:   msg,
		Retryable: false,
	}
}

func NewValidationError(msg string) *YitianError {
	return &YitianError{
		Type:      ErrorTypeValidation,
		Message:   msg,
		Retryable: false,
	}
}

func NewFileOpsError(msg string, err error) *YitianError {
	return &YitianError{
		Type:       ErrorTypeFileOps,
		Message:    msg,
		Underlying: err,
		Retryable:  false,
	}
}

func NewExecutionError(msg string, err error) *YitianError {
	return &YitianError{
		Type:       ErrorTypeExecution,
		Message:    msg,
		Underlying: err,
		Retryable:  true,
	}
}

func NewTimeoutError(msg string) *YitianError {
	return &YitianError{
		Type:      ErrorTypeTimeout,
		Message:   msg,
		Retryable: true,
	}
}

// IsRetryable checks if an error is retryable
func IsRetryable(err error) bool {
	var yitianErr *YitianError
	if errors.As(err, &yitianErr) {
		return yitianErr.Retryable
	}
	return false
}

// GetErrorType returns the error type if it's a YitianError
func GetErrorType(err error) ErrorType {
	var yitianErr *YitianError
	if errors.As(err, &yitianErr) {
		return yitianErr.Type
	}
	return ""
}
```

### 2. 重试机制

**文件**: `internal/errors/retry.go`

```go
package errors

import (
	"context"
	"fmt"
	"time"
)

// RetryConfig defines retry behavior
type RetryConfig struct {
	MaxRetries int
	BaseDelay  time.Duration
	MaxDelay   time.Duration
	Multiplier float64
}

// DefaultRetryConfig returns sensible defaults
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries: 3,
		BaseDelay:  time.Second,
		MaxDelay:   30 * time.Second,
		Multiplier: 2.0,
	}
}

// Retry executes fn with exponential backoff
func Retry(ctx context.Context, cfg RetryConfig, fn func() error) error {
	var lastErr error
	delay := cfg.BaseDelay

	for attempt := 0; attempt <= cfg.MaxRetries; attempt++ {
		if attempt > 0 {
			// Wait before retry
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}

			// Exponential backoff
			delay = time.Duration(float64(delay) * cfg.Multiplier)
			if delay > cfg.MaxDelay {
				delay = cfg.MaxDelay
			}
		}

		err := fn()
		if err == nil {
			return nil
		}

		lastErr = err

		// Check if error is retryable
		if !IsRetryable(err) {
			return err
		}
	}

	return fmt.Errorf("max retries (%d) exceeded: %w", cfg.MaxRetries, lastErr)
}
```

### 3. 错误处理测试

**文件**: `internal/errors/errors_test.go`

```go
package errors

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestYitianError(t *testing.T) {
	tests := []struct {
		name      string
		err       *YitianError
		wantType  ErrorType
		wantRetry bool
	}{
		{
			name:      "API Error",
			err:       NewAPIError("test", nil),
			wantType:  ErrorTypeAPI,
			wantRetry: true,
		},
		{
			name:      "Auth Error",
			err:       NewAuthError("invalid key"),
			wantType:  ErrorTypeAuth,
			wantRetry: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Type != tt.wantType {
				t.Errorf("Type = %v, want %v", tt.err.Type, tt.wantType)
			}
			if tt.err.Retryable != tt.wantRetry {
				t.Errorf("Retryable = %v, want %v", tt.err.Retryable, tt.wantRetry)
			}
		})
	}
}

func TestRetry(t *testing.T) {
	t.Run("Success on first try", func(t *testing.T) {
		attempts := 0
		err := Retry(context.Background(), DefaultRetryConfig(), func() error {
			attempts++
			return nil
		})
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if attempts != 1 {
			t.Errorf("attempts = %d, want 1", attempts)
		}
	})

	t.Run("Success after retries", func(t *testing.T) {
		attempts := 0
		err := Retry(context.Background(), DefaultRetryConfig(), func() error {
			attempts++
			if attempts < 3 {
				return NewAPIError("temporary", nil)
			}
			return nil
		})
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if attempts != 3 {
			t.Errorf("attempts = %d, want 3", attempts)
		}
	})

	t.Run("Non-retryable error", func(t *testing.T) {
		attempts := 0
		err := Retry(context.Background(), DefaultRetryConfig(), func() error {
			attempts++
			return NewAuthError("invalid")
		})
		if err == nil {
			t.Error("expected error")
		}
		if attempts != 1 {
			t.Errorf("attempts = %d, want 1", attempts)
		}
	})
}
```

---

## 结构化日志

### 1. 日志系统

**文件**: `internal/logger/logger.go`

```go
package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"sync"
	"time"
)

// Level represents log severity
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

var levelNames = [...]string{"DEBUG", "INFO", "WARN", "ERROR"}

func (l Level) String() string {
	if l < LevelDebug || l > LevelError {
		return "UNKNOWN"
	}
	return levelNames[l]
}

// Logger provides structured logging
type Logger struct {
	level  Level
	logger *log.Logger
	mu     sync.Mutex
	fields map[string]interface{}
}

// New creates a new logger
func New(level Level, output io.Writer) *Logger {
	return &Logger{
		level:  level,
		logger: log.New(output, "", 0),
		fields: make(map[string]interface{}),
	}
}

// WithField adds a field to the logger context
func (l *Logger) WithField(key string, value interface{}) *Logger {
	l.mu.Lock()
	defer l.mu.Unlock()

	newLogger := &Logger{
		level:  l.level,
		logger: l.logger,
		fields: make(map[string]interface{}),
	}
	for k, v := range l.fields {
		newLogger.fields[k] = v
	}
	newLogger.fields[key] = value
	return newLogger
}

// WithFields adds multiple fields
func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	newLogger := l
	for k, v := range fields {
		newLogger = newLogger.WithField(k, v)
	}
	return newLogger
}

func (l *Logger) log(level Level, format string, args ...interface{}) {
	if level < l.level {
		return
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	timestamp := time.Now().Format("2006-01-02 15:04:05.000")
	message := fmt.Sprintf(format, args...)

	// Build log line
	logLine := fmt.Sprintf("[%s] %s: %s", timestamp, level, message)

	// Add fields if any
	if len(l.fields) > 0 {
		logLine += " |"
		for k, v := range l.fields {
			logLine += fmt.Sprintf(" %s=%v", k, v)
		}
	}

	l.logger.Println(logLine)
}

func (l *Logger) Debug(format string, args ...interface{}) {
	l.log(LevelDebug, format, args...)
}

func (l *Logger) Info(format string, args ...interface{}) {
	l.log(LevelInfo, format, args...)
}

func (l *Logger) Warn(format string, args ...interface{}) {
	l.log(LevelWarn, format, args...)
}

func (l *Logger) Error(format string, args ...interface{}) {
	l.log(LevelError, format, args...)
}

// Global logger instance
var global *Logger
var once sync.Once

func init() {
	once.Do(func() {
		global = New(LevelInfo, os.Stderr)
	})
}

// SetGlobal sets the global logger
func SetGlobal(l *Logger) {
	global = l
}

// GetGlobal returns the global logger
func GetGlobal() *Logger {
	return global
}

// SetLevel sets the global log level
func SetLevel(level Level) {
	global.level = level
}

// Convenience functions
func Debug(format string, args ...interface{}) { global.Debug(format, args...) }
func Info(format string, args ...interface{})  { global.Info(format, args...) }
func Warn(format string, args ...interface{})  { global.Warn(format, args...) }
func Error(format string, args ...interface{}) { global.Error(format, args...) }

func WithField(key string, value interface{}) *Logger {
	return global.WithField(key, value)
}

func WithFields(fields map[string]interface{}) *Logger {
	return global.WithFields(fields)
}
```

### 2. 日志配置

**文件**: `internal/config/config.go` (更新)

```go
// Add to existing config
type Config struct {
	APIKey   string
	LogLevel string `yaml:"log_level"` // "debug", "info", "warn", "error"
	LogFile  string `yaml:"log_file"`  // Optional log file path
}

// ParseLogLevel converts string to logger.Level
func ParseLogLevel(level string) logger.Level {
	switch strings.ToLower(level) {
	case "debug":
		return logger.LevelDebug
	case "info":
		return logger.LevelInfo
	case "warn":
		return logger.LevelWarn
	case "error":
		return logger.LevelError
	default:
		return logger.LevelInfo
	}
}
```

---

## 测试框架

### 1. 测试目录结构

```
tests/
├── unit/                    # 单元测试
│   ├── api/
│   │   ├── client_test.go
│   │   └── mock_test.go
│   ├── config/
│   │   └── config_test.go
│   ├── fileops/
│   │   └── fileops_test.go
│   ├── executor/
│   │   └── executor_test.go
│   ├── tools/
│   │   ├── registry_test.go
│   │   ├── file_tools_test.go
│   │   └── exec_tools_test.go
│   └── errors/
│       └── errors_test.go
├── integration/             # 集成测试
│   ├── tool_calling_test.go
│   └── end_to_end_test.go
└── testdata/               # 测试数据
    ├── fixtures/
    └── mock_responses/
```

### 2. 测试依赖

**文件**: `go.mod` (更新)

```go
require (
	gopkg.in/yaml.v3 v3.0.1
	github.com/stretchr/testify v1.8.4  // 断言和mock
)
```

### 3. 单元测试示例

**文件**: `tests/unit/tools/registry_test.go`

```go
package tools_test

import (
	"context"
	"testing"

	"github.com/SongRunqi/agents/internal/tools"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Mock tool for testing
type mockTool struct {
	name   string
	result string
	err    error
}

func (m *mockTool) Name() string { return m.name }
func (m *mockTool) Description() string { return "mock tool" }
func (m *mockTool) InputSchema() map[string]interface{} {
	return map[string]interface{}{"type": "object"}
}
func (m *mockTool) Execute(ctx context.Context, input map[string]interface{}) (string, error) {
	return m.result, m.err
}

func TestRegistry_Register(t *testing.T) {
	registry := tools.NewRegistry()
	tool := &mockTool{name: "test_tool"}

	registry.Register(tool)

	assert.Equal(t, 1, registry.Count())
	assert.True(t, registry.Has("test_tool"))
}

func TestRegistry_Get(t *testing.T) {
	registry := tools.NewRegistry()
	tool := &mockTool{name: "test_tool"}
	registry.Register(tool)

	retrieved, ok := registry.Get("test_tool")
	require.True(t, ok)
	assert.Equal(t, "test_tool", retrieved.Name())
}

func TestRegistry_GetNonExistent(t *testing.T) {
	registry := tools.NewRegistry()

	_, ok := registry.Get("non_existent")
	assert.False(t, ok)
}
```

### 4. 集成测试框架

**文件**: `tests/integration/helper.go`

```go
package integration

import (
	"os"
	"testing"
)

// SkipIfShort skips the test if running in short mode
func SkipIfShort(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}
}

// RequireAPIKey skips test if API key is not available
func RequireAPIKey(t *testing.T) string {
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		t.Skip("ANTHROPIC_API_KEY not set, skipping integration test")
	}
	return apiKey
}

// TempDir creates a temporary directory for tests
func TempDir(t *testing.T) string {
	dir := t.TempDir()
	return dir
}
```

### 5. Makefile

**文件**: `Makefile`

```makefile
.PHONY: help build test test-unit test-integration test-coverage lint fmt clean

# Default target
help:
	@echo "Available targets:"
	@echo "  build            - Build the application"
	@echo "  test             - Run all tests"
	@echo "  test-unit        - Run unit tests only"
	@echo "  test-integration - Run integration tests"
	@echo "  test-coverage    - Generate test coverage report"
	@echo "  lint             - Run linters"
	@echo "  fmt              - Format code"
	@echo "  clean            - Clean build artifacts"

# Build
build:
	go build -o bin/yitian ./cmd/yitian

# Install dependencies
deps:
	go mod download
	go mod tidy

# Run all tests
test: test-unit test-integration

# Run unit tests
test-unit:
	go test -v -short ./...

# Run integration tests
test-integration:
	go test -v -run Integration ./tests/integration/...

# Generate coverage report
test-coverage:
	go test -cover -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"
	@go tool cover -func=coverage.out | grep total | awk '{print "Total coverage: " $$3}'

# Run tests with race detector
test-race:
	go test -race ./...

# Lint code
lint:
	golangci-lint run ./...

# Format code
fmt:
	go fmt ./...
	goimports -w .

# Clean
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html
	rm -f yitian

# Install tools
tools:
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install golang.org/x/tools/cmd/goimports@latest
```

---

## CI/CD集成

### 1. GitHub Actions

**文件**: `.github/workflows/ci.yml`

```yaml
name: CI

on:
  push:
    branches: [ main, develop, 'claude/**' ]
  pull_request:
    branches: [ main, develop ]

jobs:
  test:
    name: Test
    runs-on: ubuntu-latest
    strategy:
      matrix:
        go-version: ['1.21', '1.22']

    steps:
      - name: Checkout code
        uses: actions/checkout@v3

      - name: Set up Go
        uses: actions/setup-go@v4
        with:
          go-version: ${{ matrix.go-version }}

      - name: Cache dependencies
        uses: actions/cache@v3
        with:
          path: ~/go/pkg/mod
          key: ${{ runner.os }}-go-${{ hashFiles('**/go.sum') }}
          restore-keys: |
            ${{ runner.os }}-go-

      - name: Download dependencies
        run: go mod download

      - name: Run unit tests
        run: make test-unit

      - name: Run integration tests
        run: make test-integration
        env:
          ANTHROPIC_API_KEY: ${{ secrets.ANTHROPIC_API_KEY }}

      - name: Generate coverage
        run: make test-coverage

      - name: Upload coverage
        uses: codecov/codecov-action@v3
        with:
          files: ./coverage.out
          flags: unittests
          name: codecov-umbrella

  lint:
    name: Lint
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.21'
      - name: golangci-lint
        uses: golangci/golangci-lint-action@v3
        with:
          version: latest

  build:
    name: Build
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.21'
      - name: Build
        run: make build
      - name: Upload artifact
        uses: actions/upload-artifact@v3
        with:
          name: yitian-binary
          path: bin/yitian
```

### 2. Pre-commit Hook

**文件**: `.githooks/pre-commit`

```bash
#!/bin/bash

echo "Running pre-commit checks..."

# Format code
echo "Formatting code..."
go fmt ./...

# Run tests
echo "Running tests..."
go test -short ./...

if [ $? -ne 0 ]; then
    echo "Tests failed. Commit aborted."
    exit 1
fi

# Run linter
echo "Running linter..."
golangci-lint run ./...

if [ $? -ne 0 ]; then
    echo "Linting failed. Commit aborted."
    exit 1
fi

echo "Pre-commit checks passed!"
```

---

## 实施清单

### Week 1: 错误处理和日志

- [ ] Day 1-2: 实现错误处理系统
  - [ ] 创建 `internal/errors/errors.go`
  - [ ] 创建 `internal/errors/retry.go`
  - [ ] 编写错误处理测试
  - [ ] 更新现有代码使用新错误类型

- [ ] Day 3-4: 实现日志系统
  - [ ] 创建 `internal/logger/logger.go`
  - [ ] 更新配置支持日志级别
  - [ ] 在主程序中集成日志
  - [ ] 在所有工具中添加日志

- [ ] Day 5: 集成和测试
  - [ ] 测试错误处理和重试逻辑
  - [ ] 测试日志输出
  - [ ] 文档更新

### Week 2: 单元测试

- [ ] Day 1: 设置测试框架
  - [ ] 添加测试依赖
  - [ ] 创建测试目录结构
  - [ ] 创建 Makefile

- [ ] Day 2-3: 工具测试
  - [ ] `tools/registry_test.go`
  - [ ] `tools/file_tools_test.go`
  - [ ] `tools/exec_tools_test.go`
  - [ ] 达到 80%+ 覆盖率

- [ ] Day 4: API和核心测试
  - [ ] `api/client_test.go`
  - [ ] `fileops/fileops_test.go`
  - [ ] `executor/executor_test.go`

- [ ] Day 5: 配置和集成测试
  - [ ] `config/config_test.go`
  - [ ] 集成测试框架
  - [ ] 端到端测试

### Week 3: CI/CD和优化

- [ ] Day 1-2: CI/CD设置
  - [ ] 创建 GitHub Actions workflow
  - [ ] 配置代码覆盖率报告
  - [ ] 设置 pre-commit hooks

- [ ] Day 3-4: 测试覆盖率提升
  - [ ] 识别未覆盖代码
  - [ ] 编写额外测试
  - [ ] 达到 80%+ 目标

- [ ] Day 5: 文档和发布
  - [ ] 更新 README
  - [ ] 编写测试文档
  - [ ] 发布 v0.2.0

---

## 验收标准

### 错误处理
- ✅ 所有模块使用统一的错误类型
- ✅ 关键操作实现重试逻辑
- ✅ 错误信息清晰有用
- ✅ 错误处理测试覆盖 80%+

### 日志系统
- ✅ 支持多个日志级别
- ✅ 结构化日志输出
- ✅ 可配置日志目标
- ✅ 关键操作都有日志

### 测试覆盖
- ✅ 总体测试覆盖率 > 80%
- ✅ 核心模块覆盖率 > 90%
- ✅ 所有单元测试通过
- ✅ 集成测试可用

### CI/CD
- ✅ GitHub Actions workflow 运行
- ✅ 自动运行测试
- ✅ 代码覆盖率报告
- ✅ Lint 检查通过

---

## 成功指标

- 代码覆盖率 ≥ 80%
- CI/CD pipeline 绿色通过
- 0 个已知的严重bug
- 日志可追踪问题
- 错误信息有助于调试
