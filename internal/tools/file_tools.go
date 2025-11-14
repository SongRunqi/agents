package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/SongRunqi/agents/internal/fileops"
)

// ReadFileTool allows reading file contents
type ReadFileTool struct {
	fileOps *fileops.FileOps
}

// NewReadFileTool creates a new file reading tool
func NewReadFileTool(fileOps *fileops.FileOps) *ReadFileTool {
	return &ReadFileTool{fileOps: fileOps}
}

func (t *ReadFileTool) Name() string {
	return "read_file"
}

func (t *ReadFileTool) Description() string {
	return "Read the contents of a file. Use this to examine source code, configuration files, or any text-based files. The path should be relative to the current working directory."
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
		return "", fmt.Errorf("path must be a string")
	}

	if path == "" {
		return "", fmt.Errorf("path cannot be empty")
	}

	content, err := t.fileOps.Read(path)
	if err != nil {
		return "", fmt.Errorf("failed to read file %s: %w", path, err)
	}

	return content, nil
}

// WriteFileTool allows writing to files
type WriteFileTool struct {
	fileOps *fileops.FileOps
}

// NewWriteFileTool creates a new file writing tool
func NewWriteFileTool(fileOps *fileops.FileOps) *WriteFileTool {
	return &WriteFileTool{fileOps: fileOps}
}

func (t *WriteFileTool) Name() string {
	return "write_file"
}

func (t *WriteFileTool) Description() string {
	return "Write content to a file. This will create the file if it doesn't exist, or overwrite it if it does. Parent directories will be created automatically."
}

func (t *WriteFileTool) InputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"path": map[string]interface{}{
				"type":        "string",
				"description": "Path to the file to write (relative to working directory)",
			},
			"content": map[string]interface{}{
				"type":        "string",
				"description": "Content to write to the file",
			},
		},
		"required": []string{"path", "content"},
	}
}

func (t *WriteFileTool) Execute(ctx context.Context, input map[string]interface{}) (string, error) {
	path, ok := input["path"].(string)
	if !ok {
		return "", fmt.Errorf("path must be a string")
	}

	content, ok := input["content"].(string)
	if !ok {
		return "", fmt.Errorf("content must be a string")
	}

	if path == "" {
		return "", fmt.Errorf("path cannot be empty")
	}

	err := t.fileOps.Write(path, content)
	if err != nil {
		return "", fmt.Errorf("failed to write file %s: %w", path, err)
	}

	return fmt.Sprintf("Successfully wrote %d bytes to %s", len(content), path), nil
}

// ListFilesTool allows listing directory contents
type ListFilesTool struct {
	fileOps *fileops.FileOps
}

// NewListFilesTool creates a new directory listing tool
func NewListFilesTool(fileOps *fileops.FileOps) *ListFilesTool {
	return &ListFilesTool{fileOps: fileOps}
}

func (t *ListFilesTool) Name() string {
	return "list_files"
}

func (t *ListFilesTool) Description() string {
	return "List all files and directories in a given path. Use this to understand project structure or find files."
}

func (t *ListFilesTool) InputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"path": map[string]interface{}{
				"type":        "string",
				"description": "Directory path to list (relative to working directory). Use '.' for current directory.",
			},
		},
		"required": []string{"path"},
	}
}

func (t *ListFilesTool) Execute(ctx context.Context, input map[string]interface{}) (string, error) {
	path, ok := input["path"].(string)
	if !ok {
		return "", fmt.Errorf("path must be a string")
	}

	if path == "" {
		path = "."
	}

	files, err := t.fileOps.List(path)
	if err != nil {
		return "", fmt.Errorf("failed to list directory %s: %w", path, err)
	}

	if len(files) == 0 {
		return fmt.Sprintf("Directory %s is empty", path), nil
	}

	var result strings.Builder
	result.WriteString(fmt.Sprintf("Contents of %s:\n", path))
	for _, file := range files {
		result.WriteString(fmt.Sprintf("  %s\n", file))
	}

	return result.String(), nil
}

// FindFilesTool allows searching for files by pattern
type FindFilesTool struct {
	fileOps *fileops.FileOps
}

// NewFindFilesTool creates a new file search tool
func NewFindFilesTool(fileOps *fileops.FileOps) *FindFilesTool {
	return &FindFilesTool{fileOps: fileOps}
}

func (t *FindFilesTool) Name() string {
	return "find_files"
}

func (t *FindFilesTool) Description() string {
	return "Search for files matching a pattern. Supports wildcards (* and ?). Automatically excludes common directories like node_modules and vendor."
}

func (t *FindFilesTool) InputSchema() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"pattern": map[string]interface{}{
				"type":        "string",
				"description": "File pattern to search for (e.g., '*.go', 'test_*.py', 'config.json')",
			},
		},
		"required": []string{"pattern"},
	}
}

func (t *FindFilesTool) Execute(ctx context.Context, input map[string]interface{}) (string, error) {
	pattern, ok := input["pattern"].(string)
	if !ok {
		return "", fmt.Errorf("pattern must be a string")
	}

	if pattern == "" {
		return "", fmt.Errorf("pattern cannot be empty")
	}

	files, err := t.fileOps.FindFiles(pattern)
	if err != nil {
		return "", fmt.Errorf("failed to find files matching %s: %w", pattern, err)
	}

	if len(files) == 0 {
		return fmt.Sprintf("No files found matching pattern: %s", pattern), nil
	}

	var result strings.Builder
	result.WriteString(fmt.Sprintf("Found %d file(s) matching '%s':\n", len(files), pattern))
	for _, file := range files {
		result.WriteString(fmt.Sprintf("  %s\n", file))
	}

	return result.String(), nil
}
