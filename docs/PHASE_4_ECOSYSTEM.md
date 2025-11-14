# 第四阶段：生态扩展与高级特性

> **目标**: 构建丰富的工具生态和高级特性
> **时间**: 长期持续
> **优先级**: P3 (Low)

---

## 📋 目录

1. [阶段概述](#阶段概述)
2. [Git工具集成](#git工具集成)
3. [插件系统](#插件系统)
4. [高级工具](#高级工具)
5. [Web界面](#web界面)
6. [高级特性](#高级特性)
7. [实施清单](#实施清单)

---

## 阶段概述

### 愿景
将Yitian打造成一个可扩展的AI编程平台，支持：
- 丰富的内置工具生态
- 第三方插件扩展
- 多种交互方式（CLI + Web）
- 高级AI功能

### 长期目标
- 成为开发者首选的AI助手
- 建立活跃的插件社区
- 支持团队协作
- 企业级功能

---

## Git工具集成

### 1. Git工具定义

**文件**: `internal/tools/git_tools.go`

```go
package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/SongRunqi/agents/internal/executor"
)

// GitStatusTool shows the working tree status
type GitStatusTool struct {
	executor *executor.Executor
}

func NewGitStatusTool(exec *executor.Executor) *GitStatusTool {
	return &GitStatusTool{executor: exec}
}

func (t *GitStatusTool) Name() string {
	return "git_status"
}

func (t *GitStatusTool) Description() string {
	return "Get the status of the git repository, showing modified, staged, and untracked files."
}

func (t *GitStatusTool) InputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type":       "object",
		"properties": map[string]interface{}{},
	}
}

func (t *GitStatusTool) Execute(ctx context.Context, input map[string]interface{}) (string, error) {
	result := t.executor.ExecuteShell("git status --porcelain")
	if result.Error != nil {
		return "", fmt.Errorf("git status failed: %w", result.Error)
	}

	// Parse and format output
	if result.Stdout == "" {
		return "Working tree is clean", nil
	}

	lines := strings.Split(strings.TrimSpace(result.Stdout), "\n")
	var modified, staged, untracked []string

	for _, line := range lines {
		if len(line) < 3 {
			continue
		}

		status := line[:2]
		file := strings.TrimSpace(line[2:])

		switch {
		case status == "??":
			untracked = append(untracked, file)
		case status[0] != ' ':
			staged = append(staged, file)
		case status[1] != ' ':
			modified = append(modified, file)
		}
	}

	var output strings.Builder
	if len(staged) > 0 {
		output.WriteString("Staged files:\n")
		for _, f := range staged {
			output.WriteString(fmt.Sprintf("  + %s\n", f))
		}
	}

	if len(modified) > 0 {
		output.WriteString("Modified files:\n")
		for _, f := range modified {
			output.WriteString(fmt.Sprintf("  M %s\n", f))
		}
	}

	if len(untracked) > 0 {
		output.WriteString("Untracked files:\n")
		for _, f := range untracked {
			output.WriteString(fmt.Sprintf("  ? %s\n", f))
		}
	}

	return output.String(), nil
}

// GitDiffTool shows changes in files
type GitDiffTool struct {
	executor *executor.Executor
}

func NewGitDiffTool(exec *executor.Executor) *GitDiffTool {
	return &GitDiffTool{executor: exec}
}

func (t *GitDiffTool) Name() string {
	return "git_diff"
}

func (t *GitDiffTool) Description() string {
	return "Show changes in files. Can show staged changes, unstaged changes, or diff between commits."
}

func (t *GitDiffTool) InputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"staged": map[string]interface{}{
				"type":        "boolean",
				"description": "If true, show staged changes. Default: false (unstaged)",
			},
			"file": map[string]interface{}{
				"type":        "string",
				"description": "Specific file to diff (optional)",
			},
		},
	}
}

func (t *GitDiffTool) Execute(ctx context.Context, input map[string]interface{}) (string, error) {
	cmd := "git diff"

	if staged, ok := input["staged"].(bool); ok && staged {
		cmd = "git diff --staged"
	}

	if file, ok := input["file"].(string); ok && file != "" {
		cmd += " " + file
	}

	result := t.executor.ExecuteShell(cmd)
	if result.Error != nil {
		return "", fmt.Errorf("git diff failed: %w", result.Error)
	}

	if result.Stdout == "" {
		return "No changes", nil
	}

	return result.Stdout, nil
}

// GitLogTool shows commit history
type GitLogTool struct {
	executor *executor.Executor
}

func NewGitLogTool(exec *executor.Executor) *GitLogTool {
	return &GitLogTool{executor: exec}
}

func (t *GitLogTool) Name() string {
	return "git_log"
}

func (t *GitLogTool) Description() string {
	return "Show commit history. Returns recent commits with hash, author, date, and message."
}

func (t *GitLogTool) InputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"count": map[string]interface{}{
				"type":        "number",
				"description": "Number of commits to show (default: 10)",
			},
			"file": map[string]interface{}{
				"type":        "string",
				"description": "Show commits for specific file (optional)",
			},
		},
	}
}

func (t *GitLogTool) Execute(ctx context.Context, input map[string]interface{}) (string, error) {
	count := 10
	if c, ok := input["count"].(float64); ok {
		count = int(c)
	}

	cmd := fmt.Sprintf("git log --oneline -n %d", count)

	if file, ok := input["file"].(string); ok && file != "" {
		cmd += " -- " + file
	}

	result := t.executor.ExecuteShell(cmd)
	if result.Error != nil {
		return "", fmt.Errorf("git log failed: %w", result.Error)
	}

	return result.Stdout, nil
}

// GitCommitTool creates a commit (requires confirmation)
type GitCommitTool struct {
	executor *executor.Executor
}

func NewGitCommitTool(exec *executor.Executor) *GitCommitTool {
	return &GitCommitTool{executor: exec}
}

func (t *GitCommitTool) Name() string {
	return "git_commit"
}

func (t *GitCommitTool) Description() string {
	return "Create a git commit with the staged changes. Use git_status first to see what will be committed. IMPORTANT: Ask user for confirmation before using this tool."
}

func (t *GitCommitTool) InputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"message": map[string]interface{}{
				"type":        "string",
				"description": "Commit message",
			},
			"add_all": map[string]interface{}{
				"type":        "boolean",
				"description": "If true, stage all changes before committing",
			},
		},
		"required": []string{"message"},
	}
}

func (t *GitCommitTool) Execute(ctx context.Context, input map[string]interface{}) (string, error) {
	message, ok := input["message"].(string)
	if !ok || message == "" {
		return "", fmt.Errorf("commit message is required")
	}

	// Stage all if requested
	if addAll, ok := input["add_all"].(bool); ok && addAll {
		result := t.executor.ExecuteShell("git add -A")
		if result.Error != nil {
			return "", fmt.Errorf("git add failed: %w", result.Error)
		}
	}

	// Create commit
	cmd := fmt.Sprintf("git commit -m %q", message)
	result := t.executor.ExecuteShell(cmd)
	if result.Error != nil {
		return "", fmt.Errorf("git commit failed: %w", result.Error)
	}

	return result.Stdout + "\n✅ Commit created successfully", nil
}
```

### 2. 安全的Git操作

**文件**: `internal/tools/git_safe.go`

```go
package tools

import (
	"fmt"
	"strings"
)

// GitSafetyChecker validates git operations
type GitSafetyChecker struct {
	// Dangerous operations that require confirmation
	dangerousCommands []string

	// Protected branches
	protectedBranches []string
}

// NewGitSafetyChecker creates a new safety checker
func NewGitSafetyChecker() *GitSafetyChecker {
	return &GitSafetyChecker{
		dangerousCommands: []string{
			"push --force",
			"reset --hard",
			"clean -fd",
			"rm -rf",
		},
		protectedBranches: []string{
			"main",
			"master",
			"production",
		},
	}
}

// Check validates a git command
func (c *GitSafetyChecker) Check(command string) error {
	// Check for dangerous commands
	for _, dangerous := range c.dangerousCommands {
		if strings.Contains(command, dangerous) {
			return fmt.Errorf("dangerous operation detected: %s", dangerous)
		}
	}

	// Check for force push to protected branches
	if strings.Contains(command, "push") && strings.Contains(command, "-f") {
		return fmt.Errorf("force push detected - requires explicit user confirmation")
	}

	return nil
}
```

---

## 插件系统

### 1. 插件接口

**文件**: `internal/plugins/plugin.go`

```go
package plugins

import (
	"context"

	"github.com/SongRunqi/agents/internal/tools"
)

// Plugin represents a Yitian plugin
type Plugin interface {
	// Name returns the plugin name
	Name() string

	// Version returns the plugin version
	Version() string

	// Description returns a brief description
	Description() string

	// Initialize is called when the plugin is loaded
	Initialize(ctx context.Context) error

	// Tools returns the tools provided by this plugin
	Tools() []tools.Tool

	// Cleanup is called when the plugin is unloaded
	Cleanup() error
}

// Metadata contains plugin metadata
type Metadata struct {
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Author      string   `json:"author"`
	Description string   `json:"description"`
	Homepage    string   `json:"homepage"`
	License     string   `json:"license"`
	Tags        []string `json:"tags"`
}
```

### 2. 插件加载器

**文件**: `internal/plugins/loader.go`

```go
package plugins

import (
	"fmt"
	"os"
	"path/filepath"
	"plugin"
)

// Loader manages plugin loading and lifecycle
type Loader struct {
	pluginDir string
	plugins   map[string]Plugin
}

// NewLoader creates a new plugin loader
func NewLoader(pluginDir string) *Loader {
	return &Loader{
		pluginDir: pluginDir,
		plugins:   make(map[string]Plugin),
	}
}

// Load loads a plugin from a .so file
func (l *Loader) Load(name string) (Plugin, error) {
	pluginPath := filepath.Join(l.pluginDir, name+".so")

	// Check if file exists
	if _, err := os.Stat(pluginPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("plugin not found: %s", name)
	}

	// Open plugin
	p, err := plugin.Open(pluginPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open plugin: %w", err)
	}

	// Look for NewPlugin symbol
	symPlugin, err := p.Lookup("NewPlugin")
	if err != nil {
		return nil, fmt.Errorf("plugin must export 'NewPlugin' function: %w", err)
	}

	// Cast to plugin constructor
	newPlugin, ok := symPlugin.(func() Plugin)
	if !ok {
		return nil, fmt.Errorf("NewPlugin has invalid signature")
	}

	// Create plugin instance
	pluginInstance := newPlugin()

	// Initialize plugin
	if err := pluginInstance.Initialize(context.Background()); err != nil {
		return nil, fmt.Errorf("plugin initialization failed: %w", err)
	}

	// Store plugin
	l.plugins[name] = pluginInstance

	return pluginInstance, nil
}

// LoadAll loads all plugins from the plugin directory
func (l *Loader) LoadAll() error {
	entries, err := os.ReadDir(l.pluginDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // No plugin directory, that's OK
		}
		return fmt.Errorf("failed to read plugin directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".so" {
			continue
		}

		name := entry.Name()[:len(entry.Name())-3] // Remove .so
		if _, err := l.Load(name); err != nil {
			// Log error but continue loading other plugins
			fmt.Printf("Warning: failed to load plugin %s: %v\n", name, err)
		}
	}

	return nil
}

// Get returns a loaded plugin
func (l *Loader) Get(name string) (Plugin, bool) {
	p, ok := l.plugins[name]
	return p, ok
}

// List returns all loaded plugins
func (l *Loader) List() []Plugin {
	plugins := make([]Plugin, 0, len(l.plugins))
	for _, p := range l.plugins {
		plugins = append(plugins, p)
	}
	return plugins
}

// Unload unloads a plugin
func (l *Loader) Unload(name string) error {
	p, ok := l.plugins[name]
	if !ok {
		return fmt.Errorf("plugin not loaded: %s", name)
	}

	if err := p.Cleanup(); err != nil {
		return fmt.Errorf("plugin cleanup failed: %w", err)
	}

	delete(l.plugins, name)
	return nil
}
```

### 3. 示例插件

**文件**: `plugins/example/main.go`

```go
package main

import (
	"context"
	"fmt"

	"github.com/SongRunqi/agents/internal/plugins"
	"github.com/SongRunqi/agents/internal/tools"
)

// ExamplePlugin is a sample plugin
type ExamplePlugin struct {
	initialized bool
}

// NewPlugin is the entry point (must be exported)
func NewPlugin() plugins.Plugin {
	return &ExamplePlugin{}
}

func (p *ExamplePlugin) Name() string {
	return "example-plugin"
}

func (p *ExamplePlugin) Version() string {
	return "1.0.0"
}

func (p *ExamplePlugin) Description() string {
	return "An example plugin demonstrating the plugin API"
}

func (p *ExamplePlugin) Initialize(ctx context.Context) error {
	fmt.Println("Example plugin initialized")
	p.initialized = true
	return nil
}

func (p *ExamplePlugin) Tools() []tools.Tool {
	return []tools.Tool{
		&ExampleTool{},
	}
}

func (p *ExamplePlugin) Cleanup() error {
	fmt.Println("Example plugin cleaned up")
	return nil
}

// ExampleTool is a sample tool provided by the plugin
type ExampleTool struct{}

func (t *ExampleTool) Name() string {
	return "example_tool"
}

func (t *ExampleTool) Description() string {
	return "An example tool from a plugin"
}

func (t *ExampleTool) InputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"message": map[string]interface{}{
				"type":        "string",
				"description": "Message to echo",
			},
		},
	}
}

func (t *ExampleTool) Execute(ctx context.Context, input map[string]interface{}) (string, error) {
	message, ok := input["message"].(string)
	if !ok {
		message = "Hello from example plugin!"
	}
	return fmt.Sprintf("Plugin says: %s", message), nil
}

// Build:
// go build -buildmode=plugin -o example.so main.go
```

---

## 高级工具

### 1. 数据库工具

**文件**: `internal/tools/database_tools.go`

```go
package tools

// PostgreSQL, MySQL, SQLite query tools
// Requires appropriate drivers and connection management
```

### 2. HTTP客户端工具

**文件**: `internal/tools/http_tools.go`

```go
package tools

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// HTTPGetTool performs HTTP GET requests
type HTTPGetTool struct {
	client *http.Client
}

func NewHTTPGetTool() *HTTPGetTool {
	return &HTTPGetTool{
		client: &http.Client{},
	}
}

func (t *HTTPGetTool) Name() string {
	return "http_get"
}

func (t *HTTPGetTool) Description() string {
	return "Perform an HTTP GET request and return the response body. Useful for fetching data from APIs or web pages."
}

func (t *HTTPGetTool) InputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"url": map[string]interface{}{
				"type":        "string",
				"description": "URL to fetch",
			},
			"headers": map[string]interface{}{
				"type":        "object",
				"description": "Optional HTTP headers",
			},
		},
		"required": []string{"url"},
	}
}

func (t *HTTPGetTool) Execute(ctx context.Context, input map[string]interface{}) (string, error) {
	url, ok := input["url"].(string)
	if !ok {
		return "", fmt.Errorf("url must be a string")
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// Add headers if provided
	if headers, ok := input["headers"].(map[string]interface{}); ok {
		for key, value := range headers {
			req.Header.Set(key, fmt.Sprint(value))
		}
	}

	resp, err := t.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	result := fmt.Sprintf("Status: %d\n\n%s", resp.StatusCode, string(body))
	return result, nil
}
```

### 3. 文档生成工具

**文件**: `internal/tools/docs_tools.go`

```go
package tools

// Generate documentation from code
// Support for Go docs, JSDoc, Python docstrings, etc.
```

---

## Web界面

### 1. Web服务器

**文件**: `cmd/yitian-web/main.go`

```go
package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/SongRunqi/agents/internal/api"
	"github.com/SongRunqi/agents/internal/config"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize API client
	client := api.NewClient(cfg.APIKey)

	// Setup routes
	http.HandleFunc("/", serveIndex)
	http.HandleFunc("/api/chat", handleChat(client))
	http.HandleFunc("/api/sessions", handleSessions)
	http.HandleFunc("/api/tools", handleTools)

	// Static files
	fs := http.FileServer(http.Dir("web/dist"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Start server
	port := ":8080"
	fmt.Printf("🌐 Yitian Web UI starting on http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}

func serveIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/dist/index.html")
}

func handleChat(client *api.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// WebSocket or SSE for streaming responses
		// Parse request
		// Call Claude API
		// Stream response
	}
}

func handleSessions(w http.ResponseWriter, r *http.Request) {
	// CRUD operations for sessions
}

func handleTools(w http.ResponseWriter, r *http.Request) {
	// List available tools
}
```

### 2. 前端 (示例)

**文件**: `web/src/App.jsx`

```javascript
// React-based web UI
// Features:
// - Chat interface
// - Session management
// - Tool execution visualization
// - Settings panel
// - Real-time streaming

import React, { useState } from 'react';

function App() {
  const [messages, setMessages] = useState([]);
  const [input, setInput] = useState('');

  const sendMessage = async () => {
    // Send to /api/chat
    // Handle streaming response
  };

  return (
    <div className="app">
      <div className="sidebar">
        <SessionList />
        <ToolsList />
      </div>
      <div className="chat">
        <MessageList messages={messages} />
        <ChatInput value={input} onChange={setInput} onSend={sendMessage} />
      </div>
    </div>
  );
}
```

---

## 高级特性

### 1. 语义搜索

**文件**: `internal/search/semantic.go`

```go
package search

// Use embeddings for semantic code search
// Integrate with vector database (e.g., ChromaDB, Qdrant)
// Index codebase for intelligent search
```

### 2. 代码分析

**文件**: `internal/analysis/analyzer.go`

```go
package analysis

// Static code analysis
// Complexity metrics
// Dependency graphs
// Security scanning
```

### 3. 多Agent协作

**文件**: `internal/agents/coordinator.go`

```go
package agents

// Coordinate multiple specialized agents:
// - Architect agent: Design systems
// - Developer agent: Write code
// - Tester agent: Write tests
// - Reviewer agent: Code review
```

---

## 实施清单

### Month 1: Git Integration
- [ ] Week 1: Basic Git tools
- [ ] Week 2: Safety checks
- [ ] Week 3: Advanced Git operations
- [ ] Week 4: Testing and documentation

### Month 2: Plugin System
- [ ] Week 1: Plugin interface
- [ ] Week 2: Plugin loader
- [ ] Week 3: Example plugins
- [ ] Week 4: Documentation

### Month 3: Advanced Tools
- [ ] Week 1: HTTP tools
- [ ] Week 2: Database tools (optional)
- [ ] Week 3: Documentation tools
- [ ] Week 4: Testing

### Month 4: Web Interface
- [ ] Week 1: Backend API
- [ ] Week 2: Frontend setup
- [ ] Week 3: Chat interface
- [ ] Week 4: Polish and deploy

### Ongoing: Advanced Features
- Semantic search (research)
- Multi-agent coordination (experimental)
- Enterprise features (as needed)

---

## 成功指标

- 10+ built-in tools
- Plugin ecosystem established
- Web UI functional
- Positive community feedback
- Active plugin development
- Documentation complete
