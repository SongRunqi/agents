package tools

import (
	"context"
	"fmt"

	"github.com/SongRunqi/agents/internal/executor"
)

// ExecutePythonTool allows executing Python code
type ExecutePythonTool struct {
	executor *executor.Executor
}

// NewExecutePythonTool creates a new Python execution tool
func NewExecutePythonTool(exec *executor.Executor) *ExecutePythonTool {
	return &ExecutePythonTool{executor: exec}
}

func (t *ExecutePythonTool) Name() string {
	return "execute_python"
}

func (t *ExecutePythonTool) Description() string {
	return "Execute Python code and return the output. Use this to run scripts, perform calculations, or test code snippets. The code will be executed with Python 3."
}

func (t *ExecutePythonTool) InputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"code": map[string]interface{}{
				"type":        "string",
				"description": "Python code to execute",
			},
		},
		"required": []string{"code"},
	}
}

func (t *ExecutePythonTool) Execute(ctx context.Context, input map[string]interface{}) (string, error) {
	code, ok := input["code"].(string)
	if !ok {
		return "", fmt.Errorf("code must be a string")
	}

	if code == "" {
		return "", fmt.Errorf("code cannot be empty")
	}

	result := t.executor.ExecutePython(code)

	return formatExecutionResult(result, "Python"), nil
}

// ExecuteShellTool allows executing shell commands
type ExecuteShellTool struct {
	executor *executor.Executor
}

// NewExecuteShellTool creates a new shell execution tool
func NewExecuteShellTool(exec *executor.Executor) *ExecuteShellTool {
	return &ExecuteShellTool{executor: exec}
}

func (t *ExecuteShellTool) Name() string {
	return "execute_shell"
}

func (t *ExecuteShellTool) Description() string {
	return "Execute a shell command and return the output. Use this for system operations, file manipulations, or running command-line tools. Be cautious with destructive operations."
}

func (t *ExecuteShellTool) InputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"command": map[string]interface{}{
				"type":        "string",
				"description": "Shell command to execute",
			},
		},
		"required": []string{"command"},
	}
}

func (t *ExecuteShellTool) Execute(ctx context.Context, input map[string]interface{}) (string, error) {
	command, ok := input["command"].(string)
	if !ok {
		return "", fmt.Errorf("command must be a string")
	}

	if command == "" {
		return "", fmt.Errorf("command cannot be empty")
	}

	result := t.executor.ExecuteShell(command)

	return formatExecutionResult(result, "Shell"), nil
}

// ExecuteGoTool allows executing Go code
type ExecuteGoTool struct {
	executor *executor.Executor
}

// NewExecuteGoTool creates a new Go execution tool
func NewExecuteGoTool(exec *executor.Executor) *ExecuteGoTool {
	return &ExecuteGoTool{executor: exec}
}

func (t *ExecuteGoTool) Name() string {
	return "execute_go"
}

func (t *ExecuteGoTool) Description() string {
	return "Execute Go code and return the output. The code should include package main and a main function. It will be compiled and run using 'go run'."
}

func (t *ExecuteGoTool) InputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"code": map[string]interface{}{
				"type":        "string",
				"description": "Go code to execute (must include package main and main function)",
			},
		},
		"required": []string{"code"},
	}
}

func (t *ExecuteGoTool) Execute(ctx context.Context, input map[string]interface{}) (string, error) {
	code, ok := input["code"].(string)
	if !ok {
		return "", fmt.Errorf("code must be a string")
	}

	if code == "" {
		return "", fmt.Errorf("code cannot be empty")
	}

	result := t.executor.ExecuteGo(code)

	return formatExecutionResult(result, "Go"), nil
}

// ExecuteNodeTool allows executing Node.js code
type ExecuteNodeTool struct {
	executor *executor.Executor
}

// NewExecuteNodeTool creates a new Node.js execution tool
func NewExecuteNodeTool(exec *executor.Executor) *ExecuteNodeTool {
	return &ExecuteNodeTool{executor: exec}
}

func (t *ExecuteNodeTool) Name() string {
	return "execute_node"
}

func (t *ExecuteNodeTool) Description() string {
	return "Execute Node.js/JavaScript code and return the output. Use this to run JavaScript snippets or test Node.js functionality."
}

func (t *ExecuteNodeTool) InputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"code": map[string]interface{}{
				"type":        "string",
				"description": "JavaScript code to execute with Node.js",
			},
		},
		"required": []string{"code"},
	}
}

func (t *ExecuteNodeTool) Execute(ctx context.Context, input map[string]interface{}) (string, error) {
	code, ok := input["code"].(string)
	if !ok {
		return "", fmt.Errorf("code must be a string")
	}

	if code == "" {
		return "", fmt.Errorf("code cannot be empty")
	}

	result := t.executor.ExecuteNode(code)

	return formatExecutionResult(result, "Node.js"), nil
}

// formatExecutionResult formats the execution result in a consistent way
func formatExecutionResult(result *executor.Result, language string) string {
	var output string

	output += fmt.Sprintf("=== %s Execution Result ===\n", language)
	output += fmt.Sprintf("Exit Code: %d\n", result.ExitCode)

	if result.Stdout != "" {
		output += fmt.Sprintf("\n--- STDOUT ---\n%s", result.Stdout)
	}

	if result.Stderr != "" {
		output += fmt.Sprintf("\n--- STDERR ---\n%s", result.Stderr)
	}

	if result.Error != nil {
		output += fmt.Sprintf("\n--- ERROR ---\n%v", result.Error)
	}

	if result.Success() {
		output += "\n\n✅ Execution completed successfully"
	} else {
		output += "\n\n❌ Execution failed"
	}

	return output
}
