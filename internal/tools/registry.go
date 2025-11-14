package tools

import (
	"context"
	"fmt"
)

// Tool represents a capability that Claude can invoke
type Tool interface {
	// Name returns the unique identifier for this tool
	Name() string

	// Description returns a human-readable description for Claude
	Description() string

	// InputSchema returns the JSON schema for the tool's input parameters
	InputSchema() map[string]interface{}

	// Execute runs the tool with the given input and returns the result
	Execute(ctx context.Context, input map[string]interface{}) (string, error)
}

// Registry manages the collection of available tools
type Registry struct {
	tools map[string]Tool
}

// NewRegistry creates a new empty tool registry
func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]Tool),
	}
}

// Register adds a tool to the registry
func (r *Registry) Register(tool Tool) {
	r.tools[tool.Name()] = tool
}

// Get retrieves a tool by name
func (r *Registry) Get(name string) (Tool, bool) {
	tool, ok := r.tools[name]
	return tool, ok
}

// All returns all registered tools
func (r *Registry) All() []Tool {
	result := make([]Tool, 0, len(r.tools))
	for _, tool := range r.tools {
		result = append(result, tool)
	}
	return result
}

// List returns the names of all registered tools
func (r *Registry) List() []string {
	names := make([]string, 0, len(r.tools))
	for name := range r.tools {
		names = append(names, name)
	}
	return names
}

// Count returns the number of registered tools
func (r *Registry) Count() int {
	return len(r.tools)
}

// Has checks if a tool with the given name exists
func (r *Registry) Has(name string) bool {
	_, ok := r.tools[name]
	return ok
}

// Unregister removes a tool from the registry
func (r *Registry) Unregister(name string) error {
	if !r.Has(name) {
		return fmt.Errorf("tool not found: %s", name)
	}
	delete(r.tools, name)
	return nil
}

// Clear removes all tools from the registry
func (r *Registry) Clear() {
	r.tools = make(map[string]Tool)
}
