# 第三阶段：功能增强与用户体验

> **目标**: 添加高级功能，提升用户体验
> **时间**: 3-4周
> **优先级**: P2 (Medium)

---

## 📋 目录

1. [阶段概述](#阶段概述)
2. [流式响应](#流式响应)
3. [会话管理](#会话管理)
4. [安全沙箱](#安全沙箱)
5. [多模型支持](#多模型支持)
6. [用户体验优化](#用户体验优化)
7. [实施清单](#实施清单)

---

## 阶段概述

### 当前状态
- ✅ 基础功能完整
- ✅ 测试覆盖充分
- ⚠️ 响应是阻塞的
- ❌ 无会话持久化
- ❌ 代码执行不受限制

### 目标状态
- ✅ 流式响应提升体验
- ✅ 会话可保存和恢复
- ✅ 安全沙箱保护系统
- ✅ 支持多个Claude模型
- ✅ 优秀的用户体验

---

## 流式响应

### 1. 流式API客户端

**文件**: `internal/api/stream.go`

```go
package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// StreamEvent represents a server-sent event
type StreamEvent struct {
	Type  string // "message_start", "content_block_start", "content_block_delta", etc.
	Index int    `json:"index,omitempty"`

	// For message_start
	Message *CreateMessageResponse `json:"message,omitempty"`

	// For content_block_start
	ContentBlock *Content `json:"content_block,omitempty"`

	// For content_block_delta
	Delta *ContentDelta `json:"delta,omitempty"`

	// For message_delta (stop_reason, usage updates)
	MessageDelta *MessageDelta `json:"delta,omitempty"`

	// For errors
	Error *ErrorResponse `json:"error,omitempty"`
}

type ContentDelta struct {
	Type string  `json:"type"` // "text_delta", "input_json_delta"
	Text *string `json:"text,omitempty"`
}

type MessageDelta struct {
	StopReason *string `json:"stop_reason,omitempty"`
	Usage      *Usage  `json:"usage,omitempty"`
}

type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// CreateMessageStream creates a streaming message request
func (c *Client) CreateMessageStream(ctx context.Context, req CreateMessageRequest) (<-chan StreamEvent, error) {
	eventChan := make(chan StreamEvent, 10)

	// Prepare request
	jsonData, err := json.Marshal(req)
	if err != nil {
		close(eventChan)
		return nil, fmt.Errorf("error marshaling request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", APIEndpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		close(eventChan)
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", c.apiKey)
	httpReq.Header.Set("anthropic-version", APIVersion)
	httpReq.Header.Set("Accept", "text/event-stream")

	// Send request
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		close(eventChan)
		return nil, fmt.Errorf("error sending request: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		close(eventChan)

		var errResp ErrorResponse
		if err := json.Unmarshal(body, &errResp); err != nil {
			return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
		}
		return nil, fmt.Errorf("API error: %s", errResp.Error.Message)
	}

	// Start goroutine to read stream
	go func() {
		defer close(eventChan)
		defer resp.Body.Close()

		reader := bufio.NewReader(resp.Body)

		for {
			select {
			case <-ctx.Done():
				eventChan <- StreamEvent{Error: &ErrorResponse{Type: "error"}}
				return
			default:
			}

			line, err := reader.ReadBytes('\n')
			if err != nil {
				if err != io.EOF {
					eventChan <- StreamEvent{Error: &ErrorResponse{Type: "error"}}
				}
				return
			}

			line = bytes.TrimSpace(line)
			if len(line) == 0 {
				continue
			}

			// Parse SSE format: "event: type" or "data: json"
			if bytes.HasPrefix(line, []byte("event: ")) {
				// Event type line, skip for now
				continue
			}

			if bytes.HasPrefix(line, []byte("data: ")) {
				data := bytes.TrimPrefix(line, []byte("data: "))

				var event StreamEvent
				if err := json.Unmarshal(data, &event); err != nil {
					continue // Skip malformed events
				}

				eventChan <- event
			}
		}
	}()

	return eventChan, nil
}
```

### 2. 流式UI处理

**文件**: `internal/terminal/stream.go`

```go
package terminal

import (
	"fmt"
	"strings"
)

// StreamWriter handles streaming output
type StreamWriter struct {
	buffer strings.Builder
}

// NewStreamWriter creates a new stream writer
func NewStreamWriter() *StreamWriter {
	return &StreamWriter{}
}

// Write adds text to the buffer and prints it
func (sw *StreamWriter) Write(text string) {
	sw.buffer.WriteString(text)
	fmt.Print(text)
}

// WriteWithColor writes colored text
func (sw *StreamWriter) WriteWithColor(text, color string) {
	colored := fmt.Sprintf("%s%s%s", color, text, colorReset)
	sw.buffer.WriteString(text)
	fmt.Print(colored)
}

// Flush ensures all output is displayed
func (sw *StreamWriter) Flush() {
	fmt.Println() // New line at end
}

// GetContent returns the accumulated content
func (sw *StreamWriter) GetContent() string {
	return sw.buffer.String()
}

// Clear resets the buffer
func (sw *StreamWriter) Clear() {
	sw.buffer.Reset()
}
```

### 3. 主程序集成流式响应

**文件**: `cmd/yitian/main.go` (更新handleToolCallingLoop)

```go
// Add streaming option
func handleToolCallingLoopStreaming(
	client *api.Client,
	registry *tools.Registry,
	history *[]api.Message,
	ui *terminal.UI,
) string {
	// Convert tools to API format
	apiTools := make([]api.Tool, 0)
	for _, tool := range registry.All() {
		apiTools = append(apiTools, api.Tool{
			Name:        tool.Name(),
			Description: tool.Description(),
			InputSchema: tool.InputSchema(),
		})
	}

	sys := systemPrompt
	var finalResponse strings.Builder
	streamWriter := terminal.NewStreamWriter()

	for iteration := 0; iteration < maxToolIterations; iteration++ {
		ctx := context.Background()

		// Create streaming request
		eventChan, err := client.CreateMessageStream(ctx, api.CreateMessageRequest{
			Model:     api.Model,
			MaxTokens: api.MaxTokens,
			System:    &sys,
			Messages:  *history,
			Tools:     apiTools,
		})

		if err != nil {
			ui.PrintError(fmt.Sprintf("API Error: %v", err))
			return finalResponse.String()
		}

		var currentContent []api.Content
		var stopReason string
		streamWriter.Clear()

		// Process stream events
		for event := range eventChan {
			switch event.Type {
			case "message_start":
				// Message starting
				continue

			case "content_block_start":
				// New content block starting
				if event.ContentBlock != nil {
					currentContent = append(currentContent, *event.ContentBlock)
					if event.ContentBlock.Type == "tool_use" && event.ContentBlock.Name != nil {
						fmt.Printf("\n🔧 Using tool: %s\n", *event.ContentBlock.Name)
					}
				}

			case "content_block_delta":
				// Streaming text content
				if event.Delta != nil && event.Delta.Type == "text_delta" && event.Delta.Text != nil {
					streamWriter.WriteWithColor(*event.Delta.Text, colorBlue)
				}

			case "content_block_stop":
				// Content block complete
				continue

			case "message_delta":
				// Message metadata update
				if event.MessageDelta != nil && event.MessageDelta.StopReason != nil {
					stopReason = *event.MessageDelta.StopReason
				}

			case "message_stop":
				// Message complete
				streamWriter.Flush()

			case "error":
				// Error occurred
				ui.PrintError("Stream error occurred")
				return finalResponse.String()
			}
		}

		// Add to history
		*history = append(*history, api.NewAssistantMessage(currentContent))

		// Handle based on stop reason
		if stopReason == "end_turn" || stopReason == "max_tokens" {
			finalResponse.WriteString(streamWriter.GetContent())
			return finalResponse.String()
		}

		if stopReason == "tool_use" {
			// Execute tools (same as non-streaming version)
			toolResults := executeTools(registry, currentContent, ui)
			*history = append(*history, api.NewUserMessageWithToolResults(toolResults))
			continue
		}
	}

	return finalResponse.String()
}
```

---

## 会话管理

### 1. 会话数据结构

**文件**: `internal/session/session.go`

```go
package session

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/SongRunqi/agents/internal/api"
)

// Session represents a conversation session
type Session struct {
	ID        string        `json:"id"`
	Name      string        `json:"name"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
	Messages  []api.Message `json:"messages"`
	Metadata  Metadata      `json:"metadata"`
}

// Metadata contains session metadata
type Metadata struct {
	Model      string            `json:"model"`
	TotalTokens int              `json:"total_tokens"`
	Tags       []string          `json:"tags"`
	Custom     map[string]string `json:"custom,omitempty"`
}

// Manager handles session persistence
type Manager struct {
	storePath string
}

// NewManager creates a new session manager
func NewManager(storePath string) (*Manager, error) {
	// Create sessions directory if it doesn't exist
	if err := os.MkdirAll(storePath, 0700); err != nil {
		return nil, fmt.Errorf("failed to create session directory: %w", err)
	}

	return &Manager{storePath: storePath}, nil
}

// Save saves a session to disk
func (m *Manager) Save(session *Session) error {
	session.UpdatedAt = time.Now()

	sessionPath := filepath.Join(m.storePath, session.ID+".json")
	data, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal session: %w", err)
	}

	if err := os.WriteFile(sessionPath, data, 0600); err != nil {
		return fmt.Errorf("failed to write session file: %w", err)
	}

	return nil
}

// Load loads a session from disk
func (m *Manager) Load(id string) (*Session, error) {
	sessionPath := filepath.Join(m.storePath, id+".json")
	data, err := os.ReadFile(sessionPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read session file: %w", err)
	}

	var session Session
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, fmt.Errorf("failed to unmarshal session: %w", err)
	}

	return &session, nil
}

// List returns all available sessions
func (m *Manager) List() ([]Session, error) {
	entries, err := os.ReadDir(m.storePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read session directory: %w", err)
	}

	sessions := make([]Session, 0)
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		id := entry.Name()[:len(entry.Name())-5] // Remove .json
		session, err := m.Load(id)
		if err != nil {
			continue // Skip invalid sessions
		}
		sessions = append(sessions, *session)
	}

	return sessions, nil
}

// Delete removes a session
func (m *Manager) Delete(id string) error {
	sessionPath := filepath.Join(m.storePath, id+".json")
	if err := os.Remove(sessionPath); err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}
	return nil
}

// Create creates a new session
func (m *Manager) Create(name string) *Session {
	return &Session{
		ID:        generateID(),
		Name:      name,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Messages:  make([]api.Message, 0),
		Metadata:  Metadata{Model: api.Model},
	}
}

// generateID generates a unique session ID
func generateID() string {
	return fmt.Sprintf("session_%d", time.Now().Unix())
}
```

### 2. 会话命令

**文件**: `cmd/yitian/commands.go`

```go
package main

import (
	"fmt"
	"strings"

	"github.com/SongRunqi/agents/internal/session"
	"github.com/SongRunqi/agents/internal/terminal"
)

func handleSessionCommand(parts []string, ui *terminal.UI, sessionMgr *session.Manager, currentSession **session.Session) {
	if len(parts) < 2 {
		ui.PrintError("Usage: /session <list|save|load|delete|new>")
		return
	}

	subCmd := parts[1]

	switch subCmd {
	case "list":
		handleSessionList(sessionMgr, ui)

	case "save":
		if len(parts) < 3 {
			ui.PrintError("Usage: /session save <name>")
			return
		}
		name := strings.Join(parts[2:], " ")
		handleSessionSave(currentSession, name, sessionMgr, ui)

	case "load":
		if len(parts) < 3 {
			ui.PrintError("Usage: /session load <id>")
			return
		}
		handleSessionLoad(parts[2], currentSession, sessionMgr, ui)

	case "delete":
		if len(parts) < 3 {
			ui.PrintError("Usage: /session delete <id>")
			return
		}
		handleSessionDelete(parts[2], sessionMgr, ui)

	case "new":
		handleSessionNew(currentSession, sessionMgr, ui)

	default:
		ui.PrintError(fmt.Sprintf("Unknown session command: %s", subCmd))
	}
}

func handleSessionList(mgr *session.Manager, ui *terminal.UI) {
	sessions, err := mgr.List()
	if err != nil {
		ui.PrintError(fmt.Sprintf("Failed to list sessions: %v", err))
		return
	}

	if len(sessions) == 0 {
		fmt.Println("📁 No saved sessions")
		return
	}

	fmt.Println("📁 Saved Sessions:")
	for _, sess := range sessions {
		fmt.Printf("  • %s - %s (%d messages) - %s\n",
			sess.ID,
			sess.Name,
			len(sess.Messages),
			sess.UpdatedAt.Format("2006-01-02 15:04"))
	}
}

func handleSessionSave(current **session.Session, name string, mgr *session.Manager, ui *terminal.UI) {
	if *current == nil {
		ui.PrintError("No active session to save")
		return
	}

	(*current).Name = name
	if err := mgr.Save(*current); err != nil {
		ui.PrintError(fmt.Sprintf("Failed to save session: %v", err))
		return
	}

	fmt.Printf("💾 Session saved: %s (%s)\n", name, (*current).ID)
}

func handleSessionLoad(id string, current **session.Session, mgr *session.Manager, ui *terminal.UI) {
	sess, err := mgr.Load(id)
	if err != nil {
		ui.PrintError(fmt.Sprintf("Failed to load session: %v", err))
		return
	}

	*current = sess
	fmt.Printf("📂 Session loaded: %s (%d messages)\n", sess.Name, len(sess.Messages))
}

func handleSessionDelete(id string, mgr *session.Manager, ui *terminal.UI) {
	if err := mgr.Delete(id); err != nil {
		ui.PrintError(fmt.Sprintf("Failed to delete session: %v", err))
		return
	}

	fmt.Printf("🗑️  Session deleted: %s\n", id)
}

func handleSessionNew(current **session.Session, mgr *session.Manager, ui *terminal.UI) {
	*current = mgr.Create("New Session")
	fmt.Println("✨ New session created")
}
```

---

## 安全沙箱

### 1. 沙箱配置

**文件**: `internal/sandbox/config.go`

```go
package sandbox

import (
	"time"
)

// Config defines sandbox constraints
type Config struct {
	// Resource limits
	MaxMemoryMB    int
	MaxCPUPercent  int
	MaxProcesses   int
	MaxExecutionTime time.Duration

	// File system
	AllowedPaths   []string // Whitelist
	ForbiddenPaths []string // Blacklist
	ReadOnly       bool

	// Network
	NetworkAllowed bool
	AllowedHosts   []string

	// Environment
	AllowedEnvVars []string
}

// DefaultConfig returns safe defaults
func DefaultConfig(workDir string) Config {
	return Config{
		MaxMemoryMB:      256,
		MaxCPUPercent:    50,
		MaxProcesses:     10,
		MaxExecutionTime: 60 * time.Second,

		AllowedPaths: []string{
			workDir,
			"/tmp",
		},
		ForbiddenPaths: []string{
			"/etc/passwd",
			"/etc/shadow",
			"/home",
			"/root",
		},
		ReadOnly: false,

		NetworkAllowed: false,
		AllowedHosts:   []string{},

		AllowedEnvVars: []string{
			"PATH",
			"HOME",
			"USER",
		},
	}
}
```

### 2. 路径验证

**文件**: `internal/sandbox/validator.go`

```go
package sandbox

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Validator validates operations against sandbox rules
type Validator struct {
	config Config
}

// NewValidator creates a new validator
func NewValidator(config Config) *Validator {
	return &Validator{config: config}
}

// ValidatePath checks if a path is allowed
func (v *Validator) ValidatePath(path string) error {
	// Resolve to absolute path
	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}

	// Check forbidden paths
	for _, forbidden := range v.config.ForbiddenPaths {
		if strings.HasPrefix(absPath, forbidden) {
			return fmt.Errorf("access denied: path is forbidden: %s", absPath)
		}
	}

	// Check allowed paths
	allowed := false
	for _, allowedPath := range v.config.AllowedPaths {
		if strings.HasPrefix(absPath, allowedPath) {
			allowed = true
			break
		}
	}

	if !allowed {
		return fmt.Errorf("access denied: path is not in allowed list: %s", absPath)
	}

	return nil
}

// ValidateWrite checks if writing is allowed
func (v *Validator) ValidateWrite(path string) error {
	if v.config.ReadOnly {
		return fmt.Errorf("write operation denied: sandbox is read-only")
	}
	return v.ValidatePath(path)
}
```

### 3. 沙箱执行器

**文件**: `internal/sandbox/executor.go`

```go
package sandbox

import (
	"context"
	"fmt"
	"os/exec"
	"syscall"

	"github.com/SongRunqi/agents/internal/executor"
)

// SandboxedExecutor wraps the normal executor with sandbox constraints
type SandboxedExecutor struct {
	executor  *executor.Executor
	validator *Validator
	config    Config
}

// NewSandboxedExecutor creates a new sandboxed executor
func NewSandboxedExecutor(exec *executor.Executor, config Config) *SandboxedExecutor {
	return &SandboxedExecutor{
		executor:  exec,
		validator: NewValidator(config),
		config:    config,
	}
}

// Execute runs a command with sandbox constraints
func (se *SandboxedExecutor) Execute(ctx context.Context, command string, args ...string) (*executor.Result, error) {
	// Create context with timeout
	ctx, cancel := context.WithTimeout(ctx, se.config.MaxExecutionTime)
	defer cancel()

	cmd := exec.CommandContext(ctx, command, args...)

	// Set resource limits (Unix-like systems)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		// Create new process group for isolation
		Setpgid: true,
	}

	// Note: For production, consider using:
	// - cgroups for resource limits on Linux
	// - Docker containers for full isolation
	// - gVisor for stronger sandboxing

	return se.executor.Execute(command, args...), nil
}

// ValidateFileAccess checks if file access is allowed
func (se *SandboxedExecutor) ValidateFileAccess(path string, write bool) error {
	if write {
		return se.validator.ValidateWrite(path)
	}
	return se.validator.ValidatePath(path)
}
```

---

## 多模型支持

### 1. 模型配置

**文件**: `internal/models/models.go`

```go
package models

// Model represents a Claude model
type Model struct {
	ID          string
	Name        string
	MaxTokens   int
	Description string
	CostPer1M   float64 // Cost per 1M tokens (input)
}

// Available models
var (
	Sonnet35 = Model{
		ID:          "claude-3-5-sonnet-20241022",
		Name:        "Claude 3.5 Sonnet",
		MaxTokens:   8096,
		Description: "Most intelligent model, best for complex tasks",
		CostPer1M:   3.00,
	}

	Sonnet3 = Model{
		ID:          "claude-3-sonnet-20240229",
		Name:        "Claude 3 Sonnet",
		MaxTokens:   4096,
		Description: "Balanced performance and speed",
		CostPer1M:   3.00,
	}

	Opus3 = Model{
		ID:          "claude-3-opus-20240229",
		Name:        "Claude 3 Opus",
		MaxTokens:   4096,
		Description: "Most capable model, best quality",
		CostPer1M:   15.00,
	}

	Haiku3 = Model{
		ID:          "claude-3-haiku-20240307",
		Name:        "Claude 3 Haiku",
		MaxTokens:   4096,
		Description: "Fastest model, most cost-effective",
		CostPer1M:   0.25,
	}
)

// AllModels returns all available models
func AllModels() []Model {
	return []Model{Sonnet35, Opus3, Sonnet3, Haiku3}
}

// GetModel returns a model by ID
func GetModel(id string) (*Model, bool) {
	for _, model := range AllModels() {
		if model.ID == id {
			return &model, true
		}
	}
	return nil, false
}
```

### 2. 模型切换命令

```go
// Add to commands.go
func handleModelCommand(parts []string, ui *terminal.UI, currentModel *string) {
	if len(parts) < 2 {
		// List available models
		fmt.Println("📱 Available Models:")
		for _, model := range models.AllModels() {
			indicator := " "
			if model.ID == *currentModel {
				indicator = "✓"
			}
			fmt.Printf("  %s %s - %s\n", indicator, model.Name, model.Description)
			fmt.Printf("     ID: %s (Max: %d tokens, $%.2f/1M)\n",
				model.ID, model.MaxTokens, model.CostPer1M)
		}
		return
	}

	subCmd := parts[1]
	switch subCmd {
	case "set":
		if len(parts) < 3 {
			ui.PrintError("Usage: /model set <model-name>")
			return
		}

		// Allow friendly names
		modelName := strings.ToLower(parts[2])
		var modelID string
		switch modelName {
		case "sonnet", "sonnet35", "3.5":
			modelID = models.Sonnet35.ID
		case "opus":
			modelID = models.Opus3.ID
		case "haiku":
			modelID = models.Haiku3.ID
		default:
			modelID = parts[2]
		}

		if model, ok := models.GetModel(modelID); ok {
			*currentModel = model.ID
			fmt.Printf("✅ Switched to %s\n", model.Name)
		} else {
			ui.PrintError(fmt.Sprintf("Unknown model: %s", modelName))
		}
	}
}
```

---

## 用户体验优化

### 1. 配置向导

**文件**: `internal/setup/wizard.go`

```go
package setup

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/SongRunqi/agents/internal/config"
	"github.com/SongRunqi/agents/internal/models"
)

// RunWizard runs the interactive setup wizard
func RunWizard() error {
	fmt.Println("🎉 Welcome to Yitian Setup Wizard!")
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)

	// Step 1: API Key
	fmt.Println("Step 1: Anthropic API Key")
	fmt.Print("Enter your API key (starts with sk-ant-): ")
	apiKey, _ := reader.ReadString('\n')
	apiKey = strings.TrimSpace(apiKey)

	if !strings.HasPrefix(apiKey, "sk-ant-") {
		return fmt.Errorf("invalid API key format")
	}

	// Step 2: Model selection
	fmt.Println("\nStep 2: Default Model")
	fmt.Println("Available models:")
	for i, model := range models.AllModels() {
		fmt.Printf("  %d. %s - %s\n", i+1, model.Name, model.Description)
	}
	fmt.Print("Select model (1-4) [1]: ")
	choice, _ := reader.ReadString('\n')
	choice = strings.TrimSpace(choice)
	if choice == "" {
		choice = "1"
	}

	modelIdx := 0
	fmt.Sscanf(choice, "%d", &modelIdx)
	modelIdx-- // Convert to 0-indexed

	allModels := models.AllModels()
	if modelIdx < 0 || modelIdx >= len(allModels) {
		modelIdx = 0
	}

	selectedModel := allModels[modelIdx]

	// Step 3: Log level
	fmt.Println("\nStep 3: Log Level")
	fmt.Println("  1. Info (recommended)")
	fmt.Println("  2. Debug (verbose)")
	fmt.Println("  3. Warn (quiet)")
	fmt.Print("Select log level (1-3) [1]: ")
	logChoice, _ := reader.ReadString('\n')
	logChoice = strings.TrimSpace(logChoice)
	if logChoice == "" {
		logChoice = "1"
	}

	logLevels := []string{"info", "debug", "warn"}
	logIdx := 0
	fmt.Sscanf(logChoice, "%d", &logIdx)
	logIdx--
	if logIdx < 0 || logIdx >= len(logLevels) {
		logIdx = 0
	}

	// Save configuration
	cfg := &config.Config{
		APIKey:   apiKey,
		Model:    selectedModel.ID,
		LogLevel: logLevels[logIdx],
	}

	if err := config.Save(cfg); err != nil {
		return fmt.Errorf("failed to save configuration: %w", err)
	}

	fmt.Println("\n✅ Configuration saved successfully!")
	fmt.Printf("   Model: %s\n", selectedModel.Name)
	fmt.Printf("   Log Level: %s\n", logLevels[logIdx])
	fmt.Printf("   Config file: %s\n", config.ConfigPath())
	fmt.Println("\nYou can now run 'yitian' to start the assistant!")

	return nil
}
```

### 2. 进度指示器

**文件**: `internal/terminal/progress.go`

```go
package terminal

import (
	"fmt"
	"time"
)

// Spinner provides a simple text-based spinner
type Spinner struct {
	frames []string
	delay  time.Duration
	stop   chan bool
	done   chan bool
}

// NewSpinner creates a new spinner
func NewSpinner() *Spinner {
	return &Spinner{
		frames: []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
		delay:  100 * time.Millisecond,
		stop:   make(chan bool),
		done:   make(chan bool),
	}
}

// Start starts the spinner with a message
func (s *Spinner) Start(message string) {
	go func() {
		i := 0
		for {
			select {
			case <-s.stop:
				fmt.Printf("\r%s\r", strings.Repeat(" ", len(message)+5))
				s.done <- true
				return
			default:
				fmt.Printf("\r%s %s", s.frames[i], message)
				i = (i + 1) % len(s.frames)
				time.Sleep(s.delay)
			}
		}
	}()
}

// Stop stops the spinner
func (s *Spinner) Stop() {
	s.stop <- true
	<-s.done
}
```

---

## 实施清单

### Week 1: 流式响应
- [ ] Day 1-2: 实现流式API客户端
  - [ ] `internal/api/stream.go`
  - [ ] SSE解析逻辑
  - [ ] 错误处理

- [ ] Day 3-4: UI集成
  - [ ] `internal/terminal/stream.go`
  - [ ] 主程序更新
  - [ ] 测试流式输出

- [ ] Day 5: 测试和优化
  - [ ] 集成测试
  - [ ] 性能优化
  - [ ] 文档

### Week 2: 会话管理和安全
- [ ] Day 1-2: 会话管理
  - [ ] `internal/session/session.go`
  - [ ] 会话命令
  - [ ] 测试

- [ ] Day 3-4: 安全沙箱
  - [ ] `internal/sandbox/config.go`
  - [ ] `internal/sandbox/validator.go`
  - [ ] 路径验证测试

- [ ] Day 5: 集成
  - [ ] 集成到文件工具
  - [ ] 集成到执行器
  - [ ] 测试

### Week 3: 多模型和UX
- [ ] Day 1-2: 多模型支持
  - [ ] `internal/models/models.go`
  - [ ] 模型切换命令
  - [ ] 配置持久化

- [ ] Day 3-4: 用户体验
  - [ ] 配置向导
  - [ ] 进度指示器
  - [ ] 帮助系统改进

- [ ] Day 5: 测试和文档
  - [ ] 端到端测试
  - [ ] 用户文档
  - [ ] 示例

### Week 4: 打磨和发布
- [ ] Day 1-2: Bug修复
- [ ] Day 3: 性能优化
- [ ] Day 4: 文档完善
- [ ] Day 5: 发布v0.5.0

---

## 验收标准

### 流式响应
- ✅ API调用支持流式模式
- ✅ UI实时显示输出
- ✅ 可切换阻塞/流式模式
- ✅ 错误处理完善

### 会话管理
- ✅ 可保存和加载会话
- ✅ 会话列表和元数据
- ✅ 会话删除功能
- ✅ 自动保存选项

### 安全沙箱
- ✅ 路径白名单/黑名单
- ✅ 资源限制配置
- ✅ 文件访问验证
- ✅ 安全测试通过

### 多模型
- ✅ 支持4种Claude模型
- ✅ 运行时切换模型
- ✅ 模型配置持久化
- ✅ 成本信息显示

### 用户体验
- ✅ 配置向导易用
- ✅ 进度反馈清晰
- ✅ 错误消息友好
- ✅ 帮助文档完整

---

## 成功指标

- 流式响应延迟 < 200ms
- 会话加载时间 < 1s
- 用户反馈积极
- 文档评分 > 4/5
- Bug数量 < 5个
