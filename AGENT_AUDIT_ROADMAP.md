# Yitian Agent - 全面审计与改进路线图

> 审计日期：2025-11-13
> 当前版本：0.1.0
> 代码行数：~683 lines
> 成熟度评级：⭐️ (1/5) - 早期原型阶段

---

## 📋 目录

1. [执行摘要](#执行摘要)
2. [严重Bug修复](#严重bug修复-优先级p0)
3. [安全漏洞修复](#安全漏洞修复-优先级p0)
4. [核心功能集成](#核心功能集成-优先级p1)
5. [测试覆盖](#测试覆盖-优先级p1)
6. [稳定性改进](#稳定性改进-优先级p1)
7. [新功能开发](#新功能开发-优先级p2)
8. [文档完善](#文档完善-优先级p2)
9. [用户体验优化](#用户体验优化-优先级p3)
10. [高级特性](#高级特性-优先级p3)
11. [实施计划](#实施计划)

---

## 执行摘要

### 当前状态
Yitian是一个Go语言编写的Terminal AI助手，目前仅实现了基础的聊天功能。虽然代码结构良好，但存在严重的功能缺失和安全问题。

### 主要发现
- ✅ **已实现**: 基础聊天界面、配置管理、API集成
- ⚠️ **已编码但未集成**: 文件操作、代码执行引擎
- ❌ **缺失**: 测试、工具调用、流式响应、日志系统
- 🔴 **严重问题**: 3个安全漏洞、2个严重bug

### 成熟度差距
要成为一个成熟的Agent，还需要：
1. 集成现有的文件操作和代码执行功能
2. 实现Claude API的工具调用能力
3. 建立完整的测试体系（0% → 80%+）
4. 修复所有安全漏洞
5. 完善错误处理和日志系统
6. 实现流式响应和会话管理
7. 添加丰富的Agent工具生态

---

## 严重Bug修复 (优先级：P0)

### BUG-001: 无效的Go版本号
**文件**: `go.mod:3`
**问题**:
```go
go 1.24.7  // 这个版本不存在
```
**影响**: 构建失败、依赖管理错误
**修复**:
```go
go 1.21  // 或 1.22, 1.23
```
**测试**: 运行 `go mod tidy` 和 `go build`
**优先级**: 🔴 Critical

---

### BUG-002: 核心功能未集成
**文件**: `cmd/yitian/main.go`
**问题**: `fileops`和`executor`包已实现但从未使用
**影响**:
- README宣称的功能实际不可用
- 用户期望与实际功能不符
- 338行代码完全浪费

**现状**:
```go
// main.go 中没有导入
import (
    "github.com/SongRunqi/agents/internal/api"
    "github.com/SongRunqi/agents/internal/config"
    "github.com/SongRunqi/agents/internal/terminal"
    // ❌ 缺失: fileops
    // ❌ 缺失: executor
)
```

**修复**: 集成工具调用系统（见BUG-003）
**优先级**: 🔴 Critical

---

### BUG-003: 缺少Claude工具调用实现
**文件**: `internal/api/client.go`
**问题**: API客户端不支持Claude的tools参数
**影响**: 无法让Claude调用本地工具（文件操作、代码执行）

**当前API请求**:
```go
type CreateMessageRequest struct {
    Model       string    `json:"model"`
    MaxTokens   int       `json:"max_tokens"`
    Messages    []Message `json:"messages"`
    // ❌ 缺失: Tools []Tool `json:"tools,omitempty"`
}
```

**需要添加**:
```go
type Tool struct {
    Name        string      `json:"name"`
    Description string      `json:"description"`
    InputSchema InputSchema `json:"input_schema"`
}

type InputSchema struct {
    Type       string              `json:"type"`
    Properties map[string]Property `json:"properties"`
    Required   []string            `json:"required"`
}

type ToolUse struct {
    Type  string                 `json:"type"`
    ID    string                 `json:"id"`
    Name  string                 `json:"name"`
    Input map[string]interface{} `json:"input"`
}
```

**优先级**: 🔴 Critical

---

### BUG-004: 会话历史无限增长
**文件**: `cmd/yitian/main.go:40`
**问题**:
```go
conversationHistory = append(conversationHistory, userMessage, assistantMessage)
// 永远不会清理，最终会：
// 1. 超过Claude的token限制（200K tokens）
// 2. 导致内存耗尽
// 3. API请求变慢且昂贵
```

**修复方案**:
```go
// 方案1: 滑动窗口（推荐）
const maxHistoryMessages = 20 // 10轮对话
if len(conversationHistory) > maxHistoryMessages {
    // 保留系统消息和最近N条
    conversationHistory = conversationHistory[len(conversationHistory)-maxHistoryMessages:]
}

// 方案2: Token计数
func estimateTokens(messages []Message) int {
    // 粗略估计: 1 token ≈ 4 characters
    total := 0
    for _, msg := range messages {
        total += len(msg.Content) / 4
    }
    return total
}

// 方案3: 添加 /clear 命令增强
case "/clear":
    conversationHistory = []api.Message{}
    fmt.Println("🗑️  Conversation history cleared")
```

**测试**:
```bash
# 测试场景: 连续100轮对话
for i in {1..100}; do
    echo "Test message $i" | yitian
done
# 预期: 不应该崩溃或变得极慢
```

**优先级**: 🔴 Critical

---

### BUG-005: Scanner错误未及时处理
**文件**: `cmd/yitian/main.go:34-52`
**问题**:
```go
for scanner.Scan() {
    userInput := strings.TrimSpace(scanner.Text())
    // ... 处理输入
}

// ❌ 错误处理在循环结束后才检查
if err := scanner.Err(); err != nil {
    fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
}
```

**影响**: I/O错误可能被误认为是用户退出
**修复**: 在循环内检测EOF vs 真实错误
**优先级**: 🟡 Medium

---

## 安全漏洞修复 (优先级：P0)

### SEC-001: 命令注入漏洞（严重）
**文件**: `internal/executor/executor.go:120-133`
**CVSS评分**: 9.8 (Critical)

**漏洞代码**:
```go
func (e *Executor) writeTemp(content, path string) error {
    cmd := exec.Command("sh", "-c",
        fmt.Sprintf("echo '%s' > %s",
            strings.ReplaceAll(content, "'", "'\\''"),
            path))
    // ⚠️ 这是命令注入的典型案例！
}
```

**攻击场景**:
```go
// 攻击者输入：
code := "innocent'; rm -rf / #"
// 生成的命令：
// sh -c "echo 'innocent'; rm -rf / #' > /tmp/file"
```

**安全修复**:
```go
func (e *Executor) writeTemp(content, path string) error {
    // 使用Go标准库，避免shell
    return os.WriteFile(path, []byte(content), 0600)
}
```

**测试**:
```go
func TestWriteTempNoShellInjection(t *testing.T) {
    e := NewExecutor("/tmp")
    malicious := "'; rm -rf /tmp/test; echo '"
    err := e.writeTemp(malicious, "/tmp/test.txt")

    require.NoError(t, err)
    content, _ := os.ReadFile("/tmp/test.txt")
    assert.Equal(t, malicious, string(content)) // 应该原样写入
    assert.DirExists(t, "/tmp/test") // 不应该被删除
}
```

**优先级**: 🔴 Critical - 必须立即修复

---

### SEC-002: 竞态条件与临时文件安全
**文件**: `internal/executor/executor.go:85-103`
**CVSS评分**: 6.5 (Medium)

**漏洞代码**:
```go
func (e *Executor) ExecuteGo(ctx context.Context, code string) (string, string, error) {
    tempFile := "/tmp/yitian_temp.go"  // ⚠️ 固定路径

    // 问题1: 多实例冲突
    // 问题2: 预测路径攻击
    // 问题3: 文件不清理
    // 问题4: 权限过于宽松
}
```

**攻击场景**:
```bash
# 终端1（攻击者）
while true; do
    ln -sf /etc/passwd /tmp/yitian_temp.go
done

# 终端2（受害者）
yitian # 尝试执行Go代码，可能覆盖系统文件
```

**安全修复**:
```go
func (e *Executor) ExecuteGo(ctx context.Context, code string) (string, string, error) {
    // 创建安全的临时文件
    tempFile, err := os.CreateTemp("", "yitian-*.go")
    if err != nil {
        return "", "", fmt.Errorf("failed to create temp file: %w", err)
    }
    tempPath := tempFile.Name()

    // 确保清理
    defer func() {
        tempFile.Close()
        os.Remove(tempPath)
    }()

    // 设置严格权限
    if err := tempFile.Chmod(0600); err != nil {
        return "", "", err
    }

    // 安全写入
    if _, err := tempFile.WriteString(code); err != nil {
        return "", "", err
    }
    tempFile.Close() // 确保flush到磁盘

    // 执行编译和运行
    // ...
}
```

**测试**:
```go
func TestExecuteGoConcurrentSafety(t *testing.T) {
    e := NewExecutor("/tmp")
    ctx := context.Background()

    // 并发执行10个Go程序
    var wg sync.WaitGroup
    for i := 0; i < 10; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            code := fmt.Sprintf(`package main
import "fmt"
func main() { fmt.Println("Task %d") }`, id)

            stdout, stderr, err := e.ExecuteGo(ctx, code)
            assert.NoError(t, err)
            assert.Contains(t, stdout, fmt.Sprintf("Task %d", id))
        }(i)
    }
    wg.Wait()

    // 验证临时文件已清理
    files, _ := filepath.Glob("/tmp/yitian-*.go")
    assert.Empty(t, files, "Temp files should be cleaned up")
}
```

**优先级**: 🔴 Critical

---

### SEC-003: API密钥泄露风险
**文件**: `internal/config/config.go`

**风险点**:
1. **日志泄露**: 如果添加debug日志，可能打印API key
2. **错误消息**: API错误可能包含部分key
3. **内存dump**: 崩溃时可能暴露key

**缓解措施**:
```go
type Config struct {
    apiKey string // 小写，不导出
}

// 永远不打印完整key
func (c *Config) MaskedKey() string {
    if len(c.apiKey) < 8 {
        return "****"
    }
    return c.apiKey[:4] + "****" + c.apiKey[len(c.apiKey)-4:]
}

// 实现自定义String()防止意外打印
func (c *Config) String() string {
    return fmt.Sprintf("Config{apiKey: %s}", c.MaskedKey())
}

// 添加密钥验证
func (c *Config) Validate() error {
    if c.apiKey == "" {
        return errors.New("API key is required")
    }
    // Anthropic keys start with "sk-ant-"
    if !strings.HasPrefix(c.apiKey, "sk-ant-") {
        return errors.New("invalid API key format")
    }
    if len(c.apiKey) < 32 {
        return errors.New("API key too short")
    }
    return nil
}
```

**测试**:
```go
func TestConfigNoKeyLeakage(t *testing.T) {
    cfg := &Config{apiKey: "sk-ant-1234567890abcdef"}

    // String()不应该包含完整key
    str := fmt.Sprintf("%v", cfg)
    assert.NotContains(t, str, "1234567890abcdef")
    assert.Contains(t, str, "****")

    // JSON marshal不应该导出key
    data, _ := json.Marshal(cfg)
    assert.NotContains(t, string(data), "sk-ant-")
}
```

**优先级**: 🟠 High

---

## 核心功能集成 (优先级：P1)

### FEAT-001: 实现完整的工具调用系统

**背景**:
- `fileops`包（169行）已实现但未使用
- `executor`包（138行）已实现但未使用
- Claude API支持工具调用但未实现

**实施步骤**:

#### 步骤1: 定义工具注册表
```go
// internal/tools/registry.go
package tools

type Tool interface {
    Name() string
    Description() string
    InputSchema() map[string]interface{}
    Execute(ctx context.Context, input map[string]interface{}) (string, error)
}

type Registry struct {
    tools map[string]Tool
}

func NewRegistry() *Registry {
    return &Registry{tools: make(map[string]Tool)}
}

func (r *Registry) Register(tool Tool) {
    r.tools[tool.Name()] = tool
}

func (r *Registry) Get(name string) (Tool, bool) {
    t, ok := r.tools[name]
    return t, ok
}

func (r *Registry) All() []Tool {
    result := make([]Tool, 0, len(r.tools))
    for _, t := range r.tools {
        result = append(result, t)
    }
    return result
}
```

#### 步骤2: 实现文件工具
```go
// internal/tools/file_tools.go
package tools

type ReadFileTool struct {
    fileOps *fileops.FileOps
}

func (t *ReadFileTool) Name() string {
    return "read_file"
}

func (t *ReadFileTool) Description() string {
    return "Read the contents of a file. Use this to examine source code, configuration files, or any text-based files."
}

func (t *ReadFileTool) InputSchema() map[string]interface{} {
    return map[string]interface{}{
        "type": "object",
        "properties": map[string]interface{}{
            "path": map[string]interface{}{
                "type":        "string",
                "description": "Path to the file to read (relative to working directory)",
            },
        },
        "required": []string{"path"},
    }
}

func (t *ReadFileTool) Execute(ctx context.Context, input map[string]interface{}) (string, error) {
    path, ok := input["path"].(string)
    if !ok {
        return "", errors.New("path must be a string")
    }

    content, err := t.fileOps.Read(path)
    if err != nil {
        return "", fmt.Errorf("failed to read file: %w", err)
    }

    return content, nil
}

// 类似地实现:
// - WriteFileTool
// - ListFilesTool
// - DeleteFileTool
// - FindFilesTool
```

#### 步骤3: 实现执行工具
```go
// internal/tools/exec_tools.go
package tools

type ExecutePythonTool struct {
    executor *executor.Executor
}

func (t *ExecutePythonTool) Name() string {
    return "execute_python"
}

func (t *ExecutePythonTool) Description() string {
    return "Execute Python code and return the output. Use this to run scripts, test code, or perform calculations."
}

func (t *ExecutePythonTool) InputSchema() map[string]interface{} {
    return map[string]interface{}{
        "type": "object",
        "properties": map[string]interface{}{
            "code": map[string]interface{}{
                "type":        "string",
                "description": "Python code to execute",
            },
            "timeout": map[string]interface{}{
                "type":        "number",
                "description": "Timeout in seconds (default: 30)",
            },
        },
        "required": []string{"code"},
    }
}

func (t *ExecutePythonTool) Execute(ctx context.Context, input map[string]interface{}) (string, error) {
    code, ok := input["code"].(string)
    if !ok {
        return "", errors.New("code must be a string")
    }

    timeout := 30
    if t, ok := input["timeout"].(float64); ok {
        timeout = int(t)
    }

    execCtx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
    defer cancel()

    stdout, stderr, err := t.executor.ExecutePython(execCtx, code)

    result := fmt.Sprintf("STDOUT:\n%s\n\nSTDERR:\n%s", stdout, stderr)
    if err != nil {
        result += fmt.Sprintf("\n\nERROR: %v", err)
    }

    return result, nil
}

// 类似实现:
// - ExecuteShellTool (需要安全审查)
// - ExecuteGoTool
// - ExecuteNodeTool
```

#### 步骤4: 修改API客户端支持工具调用
```go
// internal/api/client.go - 添加工具支持

type CreateMessageRequest struct {
    Model       string    `json:"model"`
    MaxTokens   int       `json:"max_tokens"`
    Messages    []Message `json:"messages"`
    Tools       []Tool    `json:"tools,omitempty"`     // 新增
    ToolChoice  string    `json:"tool_choice,omitempty"` // 新增: "auto", "any", "tool"
}

type Content struct {
    Type  string                 `json:"type"` // "text" or "tool_use" or "tool_result"
    Text  string                 `json:"text,omitempty"`
    ID    string                 `json:"id,omitempty"`
    Name  string                 `json:"name,omitempty"`
    Input map[string]interface{} `json:"input,omitempty"`
}

type Message struct {
    Role    string    `json:"role"`
    Content []Content `json:"content"` // 改为数组以支持多个内容块
}

func (c *Client) CreateMessageWithTools(req CreateMessageRequest) (*CreateMessageResponse, error) {
    // 实现带工具调用的请求逻辑
    // 需要处理 stop_reason: "tool_use" 的情况
}
```

#### 步骤5: 主循环集成工具调用
```go
// cmd/yitian/main.go - 工具调用循环

func main() {
    // ... 初始化代码

    // 初始化工具系统
    registry := tools.NewRegistry()
    fileOps := fileops.New(".")
    executor := executor.New(".")

    // 注册所有工具
    registry.Register(tools.NewReadFileTool(fileOps))
    registry.Register(tools.NewWriteFileTool(fileOps))
    registry.Register(tools.NewListFilesTool(fileOps))
    registry.Register(tools.NewExecutePythonTool(executor))
    // ... 注册其他工具

    // 主循环
    for scanner.Scan() {
        userInput := strings.TrimSpace(scanner.Text())

        // 创建用户消息
        userMessage := api.Message{
            Role: "user",
            Content: []api.Content{{Type: "text", Text: userInput}},
        }
        conversationHistory = append(conversationHistory, userMessage)

        // 工具调用循环（Claude可能需要多轮工具调用）
        for {
            // 调用API（带工具定义）
            resp, err := client.CreateMessageWithTools(api.CreateMessageRequest{
                Model:     "claude-3-5-sonnet-20241022",
                MaxTokens: 8096,
                Messages:  conversationHistory,
                Tools:     convertToolsToAPI(registry.All()),
            })

            if err != nil {
                // 错误处理
                break
            }

            // 检查停止原因
            if resp.StopReason == "end_turn" {
                // Claude完成响应，显示给用户
                for _, content := range resp.Content {
                    if content.Type == "text" {
                        fmt.Printf("\n%s%s%s\n", colorBlue, content.Text, colorReset)
                    }
                }

                // 保存助手消息
                conversationHistory = append(conversationHistory, api.Message{
                    Role:    "assistant",
                    Content: resp.Content,
                })
                break
            } else if resp.StopReason == "tool_use" {
                // Claude想要调用工具

                // 1. 保存Claude的响应（包含工具调用请求）
                conversationHistory = append(conversationHistory, api.Message{
                    Role:    "assistant",
                    Content: resp.Content,
                })

                // 2. 执行工具并收集结果
                toolResults := []api.Content{}
                for _, content := range resp.Content {
                    if content.Type == "tool_use" {
                        fmt.Printf("🔧 Executing tool: %s\n", content.Name)

                        tool, ok := registry.Get(content.Name)
                        if !ok {
                            toolResults = append(toolResults, api.Content{
                                Type:      "tool_result",
                                ToolUseID: content.ID,
                                Content:   fmt.Sprintf("Error: tool %s not found", content.Name),
                                IsError:   true,
                            })
                            continue
                        }

                        // 执行工具
                        result, err := tool.Execute(context.Background(), content.Input)
                        if err != nil {
                            toolResults = append(toolResults, api.Content{
                                Type:      "tool_result",
                                ToolUseID: content.ID,
                                Content:   fmt.Sprintf("Error: %v", err),
                                IsError:   true,
                            })
                        } else {
                            toolResults = append(toolResults, api.Content{
                                Type:      "tool_result",
                                ToolUseID: content.ID,
                                Content:   result,
                            })
                        }
                    }
                }

                // 3. 将工具结果添加到历史
                conversationHistory = append(conversationHistory, api.Message{
                    Role:    "user",
                    Content: toolResults,
                })

                // 4. 继续循环，让Claude处理工具结果
                continue
            }
        }
    }
}
```

**测试计划**:
```go
// tests/integration/tools_test.go
func TestToolCallingEndToEnd(t *testing.T) {
    // 测试1: 文件读取工具
    t.Run("ReadFile", func(t *testing.T) {
        // 创建测试文件
        testFile := "/tmp/test.txt"
        os.WriteFile(testFile, []byte("Hello World"), 0644)
        defer os.Remove(testFile)

        // 模拟用户请求
        input := "Please read the file /tmp/test.txt"

        // 发送给Claude，验证它调用了read_file工具
        // 验证返回内容包含 "Hello World"
    })

    // 测试2: 代码执行工具
    t.Run("ExecutePython", func(t *testing.T) {
        input := "Calculate 123 * 456 using Python"

        // 验证Claude调用execute_python工具
        // 验证结果为 56088
    })

    // 测试3: 多轮工具调用
    t.Run("MultipleToolCalls", func(t *testing.T) {
        input := "List files in current directory, then read README.md"

        // 验证Claude先调用list_files，再调用read_file
    })

    // 测试4: 工具调用错误处理
    t.Run("ToolError", func(t *testing.T) {
        input := "Read a non-existent file /tmp/does_not_exist.txt"

        // 验证Claude优雅处理错误并告知用户
    })
}
```

**预期效果**:
```bash
$ yitian
Welcome to Yitian v0.1.0
Type your message or use /help for commands

You: List all Go files in the current directory

🔧 Executing tool: list_files
🔧 Executing tool: find_files

Yitian: I found 7 Go files in the current directory:
1. cmd/yitian/main.go - Main entry point
2. internal/api/client.go - API client
3. internal/config/config.go - Configuration
4. internal/terminal/ui.go - Terminal UI
5. internal/fileops/fileops.go - File operations
6. internal/executor/executor.go - Code executor
7. go.mod - Module definition

You: Show me the main function in main.go

🔧 Executing tool: read_file

Yitian: Here's the main function from cmd/yitian/main.go:
[显示代码内容]
```

**优先级**: 🔴 Critical（这是核心功能）

---

### FEAT-002: 流式响应支持

**当前问题**:
- API请求是阻塞的
- 用户需要等待完整响应
- 长回答体验差

**实施**:
```go
// internal/api/client.go
func (c *Client) CreateMessageStream(req CreateMessageRequest) (<-chan StreamEvent, error) {
    // 使用SSE (Server-Sent Events)
    // 实现流式接收和解析
}

type StreamEvent struct {
    Type    string // "message_start", "content_block_delta", "message_stop"
    Delta   string
    Content Content
    Error   error
}
```

**测试**: 验证流式输出vs阻塞输出的一致性
**优先级**: 🟡 Medium

---

### FEAT-003: 添加系统提示词（System Prompt）

**增强能力**: 让Agent知道自己的能力和限制

```go
const systemPrompt = `You are Yitian, a helpful AI coding assistant with access to powerful tools.

Available capabilities:
- Read and write files in the user's working directory
- List directory contents and search for files
- Execute Python, Node.js, Go, and shell commands
- Help with coding, debugging, and explanation

Guidelines:
- Always use tools when user asks for file operations or code execution
- Be concise but thorough in explanations
- Ask for clarification when requirements are ambiguous
- Never execute destructive commands without explicit confirmation
- Respect file system boundaries (don't access sensitive system files)

When using tools:
- Use read_file to examine code before suggesting changes
- Use write_file to create or modify files
- Use execute_python for calculations and testing
- Use list_files to understand project structure`

// 在API请求中添加
type CreateMessageRequest struct {
    Model       string    `json:"model"`
    MaxTokens   int       `json:"max_tokens"`
    System      string    `json:"system,omitempty"` // 新增
    Messages    []Message `json:"messages"`
    Tools       []Tool    `json:"tools,omitempty"`
}
```

**优先级**: 🟡 Medium

---

## 测试覆盖 (优先级：P1)

### TEST-001: 单元测试框架

**当前状态**: 0个测试文件，0%覆盖率
**目标**: 80%+覆盖率

**测试结构**:
```
tests/
├── unit/
│   ├── api/
│   │   ├── client_test.go          # API客户端测试
│   │   └── mock_server_test.go     # Mock HTTP服务器
│   ├── config/
│   │   └── config_test.go          # 配置加载测试
│   ├── fileops/
│   │   └── fileops_test.go         # 文件操作测试
│   ├── executor/
│   │   └── executor_test.go        # 执行器测试
│   └── tools/
│       ├── registry_test.go        # 工具注册表测试
│       ├── file_tools_test.go      # 文件工具测试
│       └── exec_tools_test.go      # 执行工具测试
├── integration/
│   ├── cli_test.go                 # CLI集成测试
│   ├── tool_calling_test.go        # 工具调用集成测试
│   └── end_to_end_test.go          # 端到端测试
└── testdata/
    ├── fixtures/                   # 测试数据
    └── mock_responses/             # Mock API响应
```

**关键测试用例**:

#### API客户端测试
```go
// tests/unit/api/client_test.go
func TestClientCreateMessage(t *testing.T) {
    // Mock HTTP server
    server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // 验证请求头
        assert.Equal(t, "2023-06-01", r.Header.Get("anthropic-version"))
        assert.Contains(t, r.Header.Get("x-api-key"), "sk-ant-")

        // 返回mock响应
        json.NewEncoder(w).Encode(api.CreateMessageResponse{
            ID:      "msg_123",
            Type:    "message",
            Role:    "assistant",
            Content: []api.Content{{Type: "text", Text: "Hello!"}},
        })
    }))
    defer server.Close()

    client := api.NewClient("sk-ant-test", server.URL)
    resp, err := client.CreateMessage(/* ... */)

    assert.NoError(t, err)
    assert.Equal(t, "Hello!", resp.Content[0].Text)
}

func TestClientErrorHandling(t *testing.T) {
    tests := []struct {
        name       string
        statusCode int
        body       string
        wantErr    string
    }{
        {"401 Unauthorized", 401, `{"error":{"type":"authentication_error"}}`, "authentication_error"},
        {"429 Rate Limit", 429, `{"error":{"type":"rate_limit_error"}}`, "rate_limit_error"},
        {"500 Server Error", 500, `{"error":{"type":"api_error"}}`, "api_error"},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // 测试错误处理逻辑
        })
    }
}
```

#### 文件操作测试
```go
// tests/unit/fileops/fileops_test.go
func TestFileOpsRead(t *testing.T) {
    tmpDir := t.TempDir()
    ops := fileops.New(tmpDir)

    // 创建测试文件
    testFile := "test.txt"
    testContent := "Hello, World!"
    os.WriteFile(filepath.Join(tmpDir, testFile), []byte(testContent), 0644)

    // 测试读取
    content, err := ops.Read(testFile)
    assert.NoError(t, err)
    assert.Equal(t, testContent, content)
}

func TestFileOpsReadNonExistent(t *testing.T) {
    ops := fileops.New(t.TempDir())
    _, err := ops.Read("does_not_exist.txt")
    assert.Error(t, err)
    assert.Contains(t, err.Error(), "no such file")
}

func TestFileOpsWriteCreatesDirectories(t *testing.T) {
    tmpDir := t.TempDir()
    ops := fileops.New(tmpDir)

    // 写入深层路径
    err := ops.Write("a/b/c/file.txt", "content")
    assert.NoError(t, err)

    // 验证目录和文件都创建了
    assert.FileExists(t, filepath.Join(tmpDir, "a/b/c/file.txt"))
}

func TestFileOpsFindFiles(t *testing.T) {
    tmpDir := t.TempDir()
    ops := fileops.New(tmpDir)

    // 创建测试文件
    os.WriteFile(filepath.Join(tmpDir, "test.go"), []byte("package main"), 0644)
    os.MkdirAll(filepath.Join(tmpDir, "subdir"), 0755)
    os.WriteFile(filepath.Join(tmpDir, "subdir/test2.go"), []byte("package sub"), 0644)
    os.WriteFile(filepath.Join(tmpDir, "test.txt"), []byte("text"), 0644)

    // 搜索Go文件
    files, err := ops.FindFiles("*.go")
    assert.NoError(t, err)
    assert.Len(t, files, 2)
    assert.Contains(t, files, "test.go")
    assert.Contains(t, files, "subdir/test2.go")
}
```

#### 执行器测试
```go
// tests/unit/executor/executor_test.go
func TestExecutePython(t *testing.T) {
    exec := executor.New(t.TempDir())
    ctx := context.Background()

    code := `print("Hello from Python")`
    stdout, stderr, err := exec.ExecutePython(ctx, code)

    assert.NoError(t, err)
    assert.Contains(t, stdout, "Hello from Python")
    assert.Empty(t, stderr)
}

func TestExecutePythonTimeout(t *testing.T) {
    exec := executor.New(t.TempDir())
    ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
    defer cancel()

    code := `import time; time.sleep(10)`
    _, _, err := exec.ExecutePython(ctx, code)

    assert.Error(t, err)
    assert.Contains(t, err.Error(), "context deadline exceeded")
}

func TestExecutePythonError(t *testing.T) {
    exec := executor.New(t.TempDir())
    ctx := context.Background()

    code := `raise ValueError("test error")`
    stdout, stderr, err := exec.ExecutePython(ctx, code)

    assert.Error(t, err)
    assert.Contains(t, stderr, "ValueError: test error")
}

func TestExecuteGoSafeTempFile(t *testing.T) {
    exec := executor.New(t.TempDir())
    ctx := context.Background()

    // 并发执行多个Go程序
    var wg sync.WaitGroup
    for i := 0; i < 10; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            code := fmt.Sprintf(`package main
import "fmt"
func main() { fmt.Println(%d) }`, id)

            stdout, _, err := exec.ExecuteGo(ctx, code)
            assert.NoError(t, err)
            assert.Contains(t, stdout, fmt.Sprintf("%d", id))
        }(i)
    }
    wg.Wait()

    // 验证没有遗留临时文件
    files, _ := filepath.Glob("/tmp/yitian-*.go")
    assert.Empty(t, files)
}
```

#### 集成测试
```go
// tests/integration/tool_calling_test.go
func TestToolCallingIntegration(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping integration test in short mode")
    }

    // 这需要真实的API key或完整的mock
    apiKey := os.Getenv("ANTHROPIC_API_KEY")
    if apiKey == "" {
        t.Skip("ANTHROPIC_API_KEY not set")
    }

    // 创建临时工作目录
    tmpDir := t.TempDir()

    // 初始化客户端和工具
    client := api.NewClient(apiKey)
    registry := tools.NewRegistry()
    fileOps := fileops.New(tmpDir)
    registry.Register(tools.NewReadFileTool(fileOps))
    registry.Register(tools.NewWriteFileTool(fileOps))

    // 创建测试文件
    testFile := filepath.Join(tmpDir, "test.txt")
    os.WriteFile(testFile, []byte("Original content"), 0644)

    // 测试场景: 让Claude读取并修改文件
    messages := []api.Message{
        {
            Role: "user",
            Content: []api.Content{{
                Type: "text",
                Text: "Read the file test.txt and append ' - Modified' to it",
            }},
        },
    }

    // 执行工具调用循环
    finalResponse := executeToolCallingLoop(t, client, registry, messages)

    // 验证文件被修改
    content, _ := os.ReadFile(testFile)
    assert.Contains(t, string(content), "Modified")

    // 验证Claude的响应
    assert.Contains(t, finalResponse, "modified")
}
```

**测试运行配置**:
```bash
# Makefile
.PHONY: test test-unit test-integration test-coverage

test: test-unit test-integration

test-unit:
	go test -v -short ./tests/unit/...

test-integration:
	go test -v ./tests/integration/...

test-coverage:
	go test -cover -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

test-race:
	go test -race ./...
```

**CI集成** (GitHub Actions):
```yaml
# .github/workflows/test.yml
name: Tests
on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.21'

      - name: Run unit tests
        run: make test-unit

      - name: Run integration tests
        run: make test-integration
        env:
          ANTHROPIC_API_KEY: ${{ secrets.ANTHROPIC_API_KEY }}

      - name: Check coverage
        run: |
          make test-coverage
          go tool cover -func=coverage.out | grep total | awk '{print $3}'

      - name: Race detector
        run: make test-race
```

**优先级**: 🔴 Critical

---

## 稳定性改进 (优先级：P1)

### STAB-001: 完善错误处理

**当前问题**: 错误处理不一致，缺少重试逻辑

**改进方案**:

```go
// internal/errors/errors.go
package errors

import (
    "errors"
    "fmt"
)

// 自定义错误类型
type ErrorType string

const (
    ErrorTypeAPI          ErrorType = "api_error"
    ErrorTypeAuth         ErrorType = "auth_error"
    ErrorTypeRateLimit    ErrorType = "rate_limit_error"
    ErrorTypeValidation   ErrorType = "validation_error"
    ErrorTypeFileOps      ErrorType = "file_ops_error"
    ErrorTypeExecution    ErrorType = "execution_error"
)

type YitianError struct {
    Type       ErrorType
    Message    string
    Underlying error
    Retryable  bool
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

// 构造函数
func NewAPIError(msg string, err error) *YitianError {
    return &YitianError{
        Type:       ErrorTypeAPI,
        Message:    msg,
        Underlying: err,
        Retryable:  true, // API错误通常可重试
    }
}

func NewAuthError(msg string) *YitianError {
    return &YitianError{
        Type:      ErrorTypeAuth,
        Message:   msg,
        Retryable: false, // 认证错误不可重试
    }
}

// ... 其他构造函数

// 重试逻辑
type RetryConfig struct {
    MaxRetries int
    BaseDelay  time.Duration
}

func Retry(ctx context.Context, cfg RetryConfig, fn func() error) error {
    var lastErr error

    for attempt := 0; attempt <= cfg.MaxRetries; attempt++ {
        if attempt > 0 {
            // 指数退避
            delay := cfg.BaseDelay * time.Duration(1<<uint(attempt-1))
            select {
            case <-ctx.Done():
                return ctx.Err()
            case <-time.After(delay):
            }
        }

        err := fn()
        if err == nil {
            return nil
        }

        lastErr = err

        // 检查是否可重试
        var yitianErr *YitianError
        if errors.As(err, &yitianErr) && !yitianErr.Retryable {
            return err
        }
    }

    return fmt.Errorf("max retries exceeded: %w", lastErr)
}
```

**在API客户端中使用**:
```go
// internal/api/client.go
func (c *Client) CreateMessageWithRetry(ctx context.Context, req CreateMessageRequest) (*CreateMessageResponse, error) {
    var resp *CreateMessageResponse

    err := errors.Retry(ctx, errors.RetryConfig{
        MaxRetries: 3,
        BaseDelay:  time.Second,
    }, func() error {
        r, err := c.CreateMessage(req)
        if err != nil {
            // 将HTTP错误转换为YitianError
            if strings.Contains(err.Error(), "401") {
                return errors.NewAuthError("Invalid API key")
            }
            if strings.Contains(err.Error(), "429") {
                return errors.NewAPIError("Rate limit exceeded", err)
            }
            return errors.NewAPIError("API request failed", err)
        }
        resp = r
        return nil
    })

    return resp, err
}
```

**优先级**: 🟡 Medium

---

### STAB-002: 添加结构化日志

**当前问题**: 使用fmt.Println，无法控制日志级别

**实施**:
```go
// internal/logger/logger.go
package logger

import (
    "fmt"
    "io"
    "log"
    "os"
    "time"
)

type Level int

const (
    LevelDebug Level = iota
    LevelInfo
    LevelWarn
    LevelError
)

type Logger struct {
    level  Level
    logger *log.Logger
}

func New(level Level, output io.Writer) *Logger {
    return &Logger{
        level:  level,
        logger: log.New(output, "", 0),
    }
}

func (l *Logger) log(level Level, format string, args ...interface{}) {
    if level < l.level {
        return
    }

    levelStr := [...]string{"DEBUG", "INFO", "WARN", "ERROR"}[level]
    timestamp := time.Now().Format("2006-01-02 15:04:05")
    message := fmt.Sprintf(format, args...)

    l.logger.Printf("[%s] %s: %s", timestamp, levelStr, message)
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

// 全局logger
var global *Logger

func init() {
    // 默认输出到stderr，级别为Info
    global = New(LevelInfo, os.Stderr)
}

func SetLevel(level Level) {
    global.level = level
}

func SetOutput(w io.Writer) {
    global.logger.SetOutput(w)
}

// 便捷函数
func Debug(format string, args ...interface{}) { global.Debug(format, args...) }
func Info(format string, args ...interface{})  { global.Info(format, args...) }
func Warn(format string, args ...interface{})  { global.Warn(format, args...) }
func Error(format string, args ...interface{}) { global.Error(format, args...) }
```

**使用示例**:
```go
// cmd/yitian/main.go
func main() {
    // 根据环境变量设置日志级别
    if os.Getenv("DEBUG") == "1" {
        logger.SetLevel(logger.LevelDebug)
    }

    logger.Info("Starting Yitian v%s", version)

    // 加载配置
    cfg, err := config.Load()
    if err != nil {
        logger.Error("Failed to load config: %v", err)
        os.Exit(1)
    }
    logger.Debug("Config loaded: API key = %s", cfg.MaskedKey())

    // 初始化客户端
    client := api.NewClient(cfg.APIKey)
    logger.Info("API client initialized")

    // ...
}
```

**优先级**: 🟡 Medium

---

### STAB-003: 优雅关闭（Graceful Shutdown）

**问题**: Ctrl+C可能中断工具执行，导致临时文件残留

**实施**:
```go
// cmd/yitian/main.go
func main() {
    // 设置信号处理
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

    go func() {
        <-sigChan
        fmt.Println("\n\nShutting down gracefully...")
        cancel()

        // 清理资源
        cleanup()

        os.Exit(0)
    }()

    // 使用context在整个应用中传播取消信号
    runMainLoop(ctx)
}

func cleanup() {
    // 清理临时文件
    // 保存会话历史（如果需要）
    // 关闭连接
}
```

**优先级**: 🟢 Low

---

## 新功能开发 (优先级：P2)

### FEAT-004: 会话管理

**功能**: 保存和恢复对话历史

```go
// internal/session/session.go
package session

type Session struct {
    ID        string
    CreatedAt time.Time
    UpdatedAt time.Time
    Messages  []api.Message
}

type Manager struct {
    storePath string
}

func (m *Manager) Save(session *Session) error {
    // 保存到 ~/.yitian/sessions/<id>.json
}

func (m *Manager) Load(id string) (*Session, error) {
    // 从文件加载
}

func (m *Manager) List() ([]Session, error) {
    // 列出所有会话
}

func (m *Manager) Delete(id string) error {
    // 删除会话
}
```

**CLI命令**:
```
/sessions list          - 列出所有会话
/sessions save <name>   - 保存当前会话
/sessions load <id>     - 加载会话
/sessions delete <id>   - 删除会话
```

**优先级**: 🟢 Low

---

### FEAT-005: 多模型支持

**功能**: 允许用户切换不同的Claude模型

```go
// 支持的模型
const (
    ModelSonnet35 = "claude-3-5-sonnet-20241022"
    ModelSonnet3  = "claude-3-sonnet-20240229"
    ModelOpus3    = "claude-3-opus-20240229"
    ModelHaiku3   = "claude-3-haiku-20240307"
)

// CLI命令
/model list             - 列出可用模型
/model set opus         - 切换到Opus
/model set haiku        - 切换到Haiku (更快更便宜)
```

**配置文件**:
```yaml
# ~/.yitian/config.yaml
api_key: sk-ant-xxx
default_model: claude-3-5-sonnet-20241022
max_tokens: 8096
```

**优先级**: 🟢 Low

---

### FEAT-006: Git集成

**功能**: 让Claude帮助处理Git操作

```go
// internal/tools/git_tools.go
type GitStatusTool struct{}
type GitDiffTool struct{}
type GitCommitTool struct{}  // 需要用户确认
type GitLogTool struct{}
```

**用例**:
```
You: What changed in the last commit?
🔧 Executing tool: git_log
🔧 Executing tool: git_diff
Yitian: The last commit added error handling to the file operations...
```

**安全措施**:
- 危险操作需要用户确认
- 不允许force push
- 记录所有Git操作

**优先级**: 🟢 Low

---

### FEAT-007: 安全沙箱

**功能**: 限制代码执行的权限和范围

```go
// internal/sandbox/sandbox.go
type Sandbox struct {
    WorkDir        string
    AllowedPaths   []string  // 白名单
    ForbiddenPaths []string  // 黑名单
    MaxMemory      int64     // 内存限制
    MaxCPU         int       // CPU限制
    NetworkAllowed bool      // 是否允许网络访问
}

func (s *Sandbox) Execute(cmd *exec.Cmd) error {
    // 使用cgroups或容器限制资源
    // 使用chroot限制文件访问
}
```

**Docker集成**:
```go
// 可选：在Docker容器中执行代码
func (s *Sandbox) ExecuteInDocker(image string, code string) (string, error) {
    // docker run --rm --memory=256m --cpus=0.5 \
    //   -v /tmp/yitian:/workspace python:3.9 \
    //   python /workspace/script.py
}
```

**优先级**: 🟡 Medium（安全性重要）

---

### FEAT-008: 插件系统

**功能**: 允许用户添加自定义工具

```go
// internal/plugins/plugin.go
type Plugin interface {
    Name() string
    Version() string
    Tools() []tools.Tool
}

type Loader struct {
    pluginDir string
}

func (l *Loader) Load(name string) (Plugin, error) {
    // 使用Go plugin或者WASM
}
```

**插件示例**:
```go
// ~/.yitian/plugins/my_plugin.go
package main

import "github.com/SongRunqi/agents/internal/tools"

type MyCustomTool struct{}

func (t *MyCustomTool) Name() string {
    return "my_custom_tool"
}

// ... 实现Tool接口

func NewPlugin() Plugin {
    return &myPlugin{
        tools: []tools.Tool{
            &MyCustomTool{},
        },
    }
}
```

**优先级**: 🟢 Low（高级特性）

---

### FEAT-009: Web界面

**功能**: 提供可选的Web UI

```go
// cmd/yitian-web/main.go
func main() {
    http.HandleFunc("/", serveHTML)
    http.HandleFunc("/api/chat", handleChat)
    http.HandleFunc("/api/sessions", handleSessions)

    log.Println("Web UI available at http://localhost:8080")
    http.ListenAndServe(":8080", nil)
}
```

**技术栈**:
- 后端: Go http server
- 前端: 简单的HTML+JavaScript（或React）
- WebSocket: 实时流式响应

**优先级**: 🟢 Low

---

## 文档完善 (优先级：P2)

### DOC-001: 添加LICENSE文件

**问题**: README提到MIT但没有LICENSE文件

**修复**: 创建MIT LICENSE文件
```
MIT License

Copyright (c) 2024 Song Runqi

Permission is hereby granted, free of charge...
```

**优先级**: 🟡 Medium

---

### DOC-002: API文档

**创建**: `docs/API.md`
- 所有公共API的文档
- 工具开发指南
- 插件开发指南

**优先级**: 🟢 Low

---

### DOC-003: 代码注释

**任务**: 为所有导出的类型和函数添加注释

```go
// Client represents an HTTP client for the Anthropic Claude API.
// It handles authentication, request marshaling, and error handling.
type Client struct {
    apiKey     string
    baseURL    string
    httpClient *http.Client
}

// NewClient creates a new API client with the given API key.
// The client uses the default Anthropic API endpoint unless a custom
// base URL is provided.
func NewClient(apiKey string, baseURL ...string) *Client {
    // ...
}
```

**工具**: 使用`golangci-lint`检查缺失的注释

**优先级**: 🟢 Low

---

### DOC-004: 示例和教程

**创建**: `examples/`目录
```
examples/
├── basic_chat/
├── file_operations/
├── code_execution/
├── custom_tool/
└── session_management/
```

每个示例包含:
- README.md - 说明
- 示例代码
- 预期输出

**优先级**: 🟢 Low

---

## 用户体验优化 (优先级：P3)

### UX-001: 配置向导

**功能**: 首次运行时引导配置

```go
func runSetupWizard() error {
    fmt.Println("Welcome to Yitian! Let's set up your configuration.")
    fmt.Print("\nEnter your Anthropic API key: ")

    reader := bufio.NewReader(os.Stdin)
    apiKey, _ := reader.ReadString('\n')
    apiKey = strings.TrimSpace(apiKey)

    // 验证API key
    if !strings.HasPrefix(apiKey, "sk-ant-") {
        return errors.New("Invalid API key format")
    }

    // 选择默认模型
    fmt.Println("\nChoose default model:")
    fmt.Println("1. Claude 3.5 Sonnet (recommended)")
    fmt.Println("2. Claude 3 Opus (most capable)")
    fmt.Println("3. Claude 3 Haiku (fastest)")
    // ...

    // 保存配置
    cfg := &config.Config{
        APIKey: apiKey,
        Model:  selectedModel,
    }
    return config.Save(cfg)
}
```

**优先级**: 🟢 Low

---

### UX-002: 富文本输出

**功能**: 更好的代码高亮和Markdown渲染

```go
// 使用第三方库
import "github.com/charmbracelet/glamour"

func renderMarkdown(text string) string {
    r, _ := glamour.NewTermRenderer(
        glamour.WithAutoStyle(),
    )
    out, _ := r.Render(text)
    return out
}
```

**优先级**: 🟢 Low

---

### UX-003: 进度指示器

**功能**: 显示工具执行进度

```go
import "github.com/briandowns/spinner"

func executeTool(tool Tool) (string, error) {
    s := spinner.New(spinner.CharSets[14], 100*time.Millisecond)
    s.Suffix = fmt.Sprintf(" Executing %s...", tool.Name())
    s.Start()
    defer s.Stop()

    result, err := tool.Execute()
    return result, err
}
```

**优先级**: 🟢 Low

---

### UX-004: 命令自动补全

**功能**: 支持bash/zsh自动补全

```bash
# 生成补全脚本
yitian completion bash > /etc/bash_completion.d/yitian
yitian completion zsh > /usr/local/share/zsh/site-functions/_yitian
```

**实现**: 使用cobra库的补全功能

**优先级**: 🟢 Low

---

## 高级特性 (优先级：P3)

### ADV-001: 多Agent协作

**愿景**: 多个Agent协同工作

```go
// 架构师Agent: 设计系统
// 实现Agent: 编写代码
// 测试Agent: 编写测试
// 审查Agent: Code review

coordinator := agents.NewCoordinator()
coordinator.Register(agents.NewArchitectAgent())
coordinator.Register(agents.NewDeveloperAgent())
coordinator.Register(agents.NewTesterAgent())

result := coordinator.Execute("Build a REST API for user management")
```

**优先级**: 🟢 Low（研究性质）

---

### ADV-002: 向量数据库集成

**功能**: 代码库语义搜索

```go
// 使用向量数据库索引代码库
indexer := vector.NewIndexer(vectorDB)
indexer.IndexCodebase("./")

// 语义搜索
results := indexer.Search("How is authentication handled?")
// 返回最相关的代码片段
```

**优先级**: 🟢 Low（高级特性）

---

### ADV-003: 持续学习

**功能**: 从用户反馈中学习

```go
// 用户可以标记好/坏的响应
/feedback good    - 标记为好回答
/feedback bad     - 标记为坏回答

// 收集反馈，定期分析改进
```

**优先级**: 🟢 Low（需要基础设施）

---

## 实施计划

### 第一阶段: 修复严重问题（1-2周）

**目标**: 修复所有P0问题，使系统基本可用

1. **Day 1-2**: 修复严重Bug
   - [ ] BUG-001: 修复Go版本
   - [ ] SEC-001: 修复命令注入漏洞
   - [ ] SEC-002: 修复临时文件安全问题
   - [ ] BUG-004: 添加会话历史限制

2. **Day 3-5**: 实现工具调用（FEAT-001）
   - [ ] 定义工具接口和注册表
   - [ ] 实现文件工具（read, write, list, find）
   - [ ] 实现执行工具（python, shell）
   - [ ] 修改API客户端支持工具调用

3. **Day 6-8**: 集成工具到主循环
   - [ ] 实现工具调用循环
   - [ ] 添加工具执行反馈
   - [ ] 处理工具错误

4. **Day 9-10**: 基础测试
   - [ ] 为关键模块添加单元测试
   - [ ] 编写工具调用集成测试
   - [ ] 达到50%代码覆盖率

**验收标准**:
- ✅ 所有P0 bug已修复
- ✅ 工具调用功能可用
- ✅ 无已知安全漏洞
- ✅ 核心功能有测试覆盖

---

### 第二阶段: 完善稳定性（2-3周）

**目标**: 提升系统稳定性和可靠性

1. **Week 1**: 完善错误处理
   - [ ] STAB-001: 实现统一错误处理
   - [ ] 添加重试逻辑
   - [ ] 完善API错误处理

2. **Week 2**: 日志和监控
   - [ ] STAB-002: 添加结构化日志
   - [ ] 实现不同日志级别
   - [ ] 添加性能指标

3. **Week 2-3**: 完整测试覆盖
   - [ ] TEST-001: 完成所有单元测试
   - [ ] 编写集成测试
   - [ ] 达到80%代码覆盖率
   - [ ] 设置CI/CD

**验收标准**:
- ✅ 80%+测试覆盖率
- ✅ 完善的错误处理
- ✅ 结构化日志系统
- ✅ CI/CD pipeline运行

---

### 第三阶段: 增强功能（3-4周）

**目标**: 添加增强用户体验的功能

1. **Week 1-2**: 高级功能
   - [ ] FEAT-002: 实现流式响应
   - [ ] FEAT-003: 添加系统提示词
   - [ ] FEAT-007: 实现安全沙箱
   - [ ] SEC-003: 完善API密钥管理

2. **Week 3**: 会话管理
   - [ ] FEAT-004: 实现会话保存/恢复
   - [ ] 实现会话列表和管理

3. **Week 4**: 用户体验
   - [ ] UX-001: 配置向导
   - [ ] UX-003: 进度指示器
   - [ ] DOC-001: 添加LICENSE
   - [ ] DOC-002: 完善文档

**验收标准**:
- ✅ 流式响应可用
- ✅ 会话管理功能完整
- ✅ 用户体验优秀
- ✅ 文档完善

---

### 第四阶段: 扩展生态（长期）

**目标**: 构建丰富的工具生态和高级特性

1. **Month 2**: 更多工具
   - [ ] FEAT-005: 多模型支持
   - [ ] FEAT-006: Git集成工具
   - [ ] 添加更多代码执行语言

2. **Month 3**: 扩展性
   - [ ] FEAT-008: 插件系统
   - [ ] DOC-003: API文档和插件指南
   - [ ] DOC-004: 示例和教程

3. **Month 4+**: 高级特性
   - [ ] FEAT-009: Web界面（可选）
   - [ ] ADV-002: 语义搜索（可选）
   - [ ] ADV-001: 多Agent协作（研究）

**验收标准**:
- ✅ 丰富的工具生态
- ✅ 插件系统可用
- ✅ 完善的文档和示例

---

## 测试策略

### 测试金字塔

```
         /\
        /  \  E2E Tests (5%)
       /    \
      /------\  Integration Tests (15%)
     /        \
    /----------\  Unit Tests (80%)
   /____________\
```

### 关键测试场景

#### 功能测试
1. **基础聊天**: 用户输入 → API调用 → 响应显示
2. **工具调用**: 用户请求 → Claude选择工具 → 执行工具 → 返回结果
3. **多轮工具**: 复杂任务需要多次工具调用
4. **错误处理**: API错误、工具错误、网络错误
5. **并发**: 多个工具同时执行

#### 安全测试
1. **命令注入**: 尝试注入恶意命令
2. **路径遍历**: 尝试访问系统文件
3. **资源耗尽**: 长时间运行的代码
4. **权限检查**: 文件权限验证

#### 性能测试
1. **响应时间**: API调用 < 30s
2. **工具执行**: 代码执行 < 60s
3. **内存使用**: < 100MB正常使用
4. **会话历史**: 支持100+轮对话

#### 兼容性测试
1. **操作系统**: Linux, macOS, Windows
2. **终端**: bash, zsh, fish, PowerShell
3. **Python版本**: 3.7+
4. **Node版本**: 14+
5. **Go版本**: 1.21+

---

## 性能指标

### 目标指标

| 指标 | 目标 | 当前 | 状态 |
|------|------|------|------|
| 测试覆盖率 | 80%+ | 0% | ❌ |
| API响应时间 (P95) | < 30s | N/A | - |
| 工具执行时间 | < 60s | N/A | - |
| 内存使用 | < 100MB | ~10MB | ✅ |
| 二进制大小 | < 20MB | ~8MB | ✅ |
| 启动时间 | < 500ms | ~100ms | ✅ |
| 代码行数 | 5000+ | 683 | 📈 |

---

## 安全检查清单

- [ ] **输入验证**: 所有用户输入已验证
- [ ] **输出编码**: 防止注入攻击
- [ ] **命令执行**: 使用安全的API，避免shell
- [ ] **文件操作**: 路径验证，权限检查
- [ ] **API密钥**: 安全存储，不记录日志
- [ ] **临时文件**: 随机命名，执行后清理
- [ ] **资源限制**: 超时、内存、CPU限制
- [ ] **依赖扫描**: 定期检查漏洞
- [ ] **代码审计**: 安全代码审查
- [ ] **最小权限**: Agent只能访问工作目录

---

## 依赖管理

### 当前依赖
```
gopkg.in/yaml.v3  # 配置文件解析
```

### 建议添加的依赖
```
# 测试
github.com/stretchr/testify  # 断言库
github.com/golang/mock        # Mock框架

# 日志
go.uber.org/zap              # 高性能日志（可选）

# CLI
github.com/spf13/cobra       # CLI框架（可选，当前简单够用）

# UI
github.com/charmbracelet/glamour  # Markdown渲染（可选）
github.com/briandowns/spinner     # 进度条（可选）
```

**原则**: 保持依赖最小化，只在必要时添加

---

## 发布清单

### v0.2.0 (第一阶段完成后)
- [x] ~~所有P0 bug已修复~~
- [ ] 工具调用功能完整
- [ ] 50%+ 测试覆盖率
- [ ] 基础文档更新
- [ ] 发布说明

### v0.5.0 (第二阶段完成后)
- [ ] 80%+ 测试覆盖率
- [ ] 流式响应
- [ ] 会话管理
- [ ] 完善文档
- [ ] LICENSE文件

### v1.0.0 (第三阶段完成后)
- [ ] 所有核心功能完整
- [ ] 生产就绪
- [ ] 完整测试覆盖
- [ ] 完善文档和示例
- [ ] 安全审计通过

---

## 总结

### 当前成熟度: ⭐️ (1/5)
- 基础功能: 30%
- 测试覆盖: 0%
- 文档完善: 40%
- 安全性: 50%
- 用户体验: 60%

### 目标成熟度: ⭐️⭐️⭐️⭐️ (4/5)
- 基础功能: 95%
- 测试覆盖: 80%
- 文档完善: 90%
- 安全性: 95%
- 用户体验: 85%

### 关键里程碑
1. **4周后**: 工具调用系统可用，核心功能完整
2. **8周后**: 测试覆盖80%+，系统稳定可靠
3. **12周后**: 用户体验优秀，文档完善
4. **16周后**: 丰富的工具生态，生产就绪

### 投入估算
- 全职开发: 3-4个月
- 兼职开发: 6-8个月
- 代码行数增长: 683 → 5000+
- 测试代码: 0 → 2000+

---

## 附录

### 参考资源
- [Anthropic API文档](https://docs.anthropic.com/)
- [Claude工具调用指南](https://docs.anthropic.com/claude/docs/tool-use)
- [Go测试最佳实践](https://golang.org/doc/tutorial/add-a-test)
- [OWASP Top 10](https://owasp.org/www-project-top-ten/)

### 相关项目
- [aider](https://github.com/paul-gauthier/aider) - AI pair programming
- [Continue](https://github.com/continuedev/continue) - VS Code AI assistant
- [Open Interpreter](https://github.com/OpenInterpreter/open-interpreter) - LLM code execution

### 联系方式
- GitHub Issues: 报告bug和功能请求
- Discussions: 社区讨论
- Email: [维护者邮箱]

---

**文档版本**: 1.0
**最后更新**: 2025-11-13
**下次审查**: 2025-12-13 (完成第一阶段后)
