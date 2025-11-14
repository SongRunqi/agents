package executor

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"
)

type Executor struct {
	workingDir string
	timeout    time.Duration
}

type Result struct {
	Stdout   string
	Stderr   string
	ExitCode int
	Error    error
}

func New(workingDir string, timeout time.Duration) *Executor {
	return &Executor{
		workingDir: workingDir,
		timeout:    timeout,
	}
}

func (e *Executor) Execute(command string, args ...string) *Result {
	ctx, cancel := context.WithTimeout(context.Background(), e.timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, command, args...)
	cmd.Dir = e.workingDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	result := &Result{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}

	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			result.Error = fmt.Errorf("command timed out after %v", e.timeout)
			result.ExitCode = -1
		} else if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
			result.Error = fmt.Errorf("command failed with exit code %d", exitErr.ExitCode())
		} else {
			result.Error = err
			result.ExitCode = -1
		}
	} else {
		result.ExitCode = 0
	}

	return result
}

func (e *Executor) ExecuteShell(command string) *Result {
	ctx, cancel := context.WithTimeout(context.Background(), e.timeout)
	defer cancel()

	var cmd *exec.Cmd
	cmd = exec.CommandContext(ctx, "sh", "-c", command)
	cmd.Dir = e.workingDir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	result := &Result{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}

	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			result.Error = fmt.Errorf("command timed out after %v", e.timeout)
			result.ExitCode = -1
		} else if exitErr, ok := err.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
			result.Error = fmt.Errorf("command failed with exit code %d", exitErr.ExitCode())
		} else {
			result.Error = err
			result.ExitCode = -1
		}
	} else {
		result.ExitCode = 0
	}

	return result
}

func (e *Executor) ExecutePython(code string) *Result {
	return e.Execute("python3", "-c", code)
}

func (e *Executor) ExecuteNode(code string) *Result {
	return e.Execute("node", "-e", code)
}

func (e *Executor) ExecuteGo(code string) *Result {
	// Create a secure temporary file with random name
	tempFile, err := os.CreateTemp("", "yitian-*.go")
	if err != nil {
		return &Result{
			Error:    fmt.Errorf("failed to create temp file: %w", err),
			ExitCode: -1,
		}
	}
	tempPath := tempFile.Name()

	// Ensure cleanup
	defer func() {
		tempFile.Close()
		os.Remove(tempPath)
	}()

	// Set strict permissions (user read/write only)
	if err := tempFile.Chmod(0600); err != nil {
		return &Result{
			Error:    fmt.Errorf("failed to set file permissions: %w", err),
			ExitCode: -1,
		}
	}

	// Write code safely using standard library
	if _, err := tempFile.WriteString(code); err != nil {
		return &Result{
			Error:    fmt.Errorf("failed to write code: %w", err),
			ExitCode: -1,
		}
	}

	// Close file before executing to ensure flush
	if err := tempFile.Close(); err != nil {
		return &Result{
			Error:    fmt.Errorf("failed to close temp file: %w", err),
			ExitCode: -1,
		}
	}

	// Execute the Go code
	return e.Execute("go", "run", tempPath)
}

func (r *Result) Success() bool {
	return r.ExitCode == 0 && r.Error == nil
}

func (r *Result) Output() string {
	if r.Stdout != "" {
		return r.Stdout
	}
	return r.Stderr
}
