package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const (
	APIEndpoint = "https://api.anthropic.com/v1/messages"
	APIVersion  = "2023-06-01"
	Model       = "claude-3-5-sonnet-20241022"
	MaxTokens   = 8096
)

type Client struct {
	apiKey     string
	httpClient *http.Client
}

// Content represents a single content block in a message
type Content struct {
	Type string `json:"type"` // "text", "tool_use", or "tool_result"

	// For text content
	Text *string `json:"text,omitempty"`

	// For tool_use content
	ID    *string                 `json:"id,omitempty"`
	Name  *string                 `json:"name,omitempty"`
	Input *map[string]interface{} `json:"input,omitempty"`

	// For tool_result content
	ToolUseID *string `json:"tool_use_id,omitempty"`
	Content   *string `json:"content,omitempty"`
	IsError   *bool   `json:"is_error,omitempty"`
}

// Message represents a conversation message
type Message struct {
	Role    string    `json:"role"` // "user" or "assistant"
	Content []Content `json:"content"`
}

// Tool represents a tool definition for Claude
type Tool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	InputSchema map[string]interface{} `json:"input_schema"`
}

// CreateMessageRequest is the request body for creating a message
type CreateMessageRequest struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	Messages  []Message `json:"messages"`
	System    *string   `json:"system,omitempty"`
	Tools     []Tool    `json:"tools,omitempty"`
}

// CreateMessageResponse is the response from creating a message
type CreateMessageResponse struct {
	ID         string    `json:"id"`
	Type       string    `json:"type"`
	Role       string    `json:"role"`
	Content    []Content `json:"content"`
	Model      string    `json:"model"`
	StopReason string    `json:"stop_reason"` // "end_turn", "tool_use", "max_tokens", etc.
	Usage      struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

// ErrorResponse represents an API error
type ErrorResponse struct {
	Type  string `json:"type"`
	Error struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

// NewClient creates a new API client
func NewClient(apiKey string) *Client {
	return &Client{
		apiKey:     apiKey,
		httpClient: &http.Client{},
	}
}

// SendMessage sends a simple text message (legacy method)
func (c *Client) SendMessage(messages []Message) (string, error) {
	req := CreateMessageRequest{
		Model:     Model,
		MaxTokens: MaxTokens,
		Messages:  messages,
	}

	resp, err := c.CreateMessage(req)
	if err != nil {
		return "", err
	}

	// Extract text from first content block
	for _, content := range resp.Content {
		if content.Type == "text" && content.Text != nil {
			return *content.Text, nil
		}
	}

	return "", fmt.Errorf("no text content in response")
}

// CreateMessage sends a message with full control over request parameters
func (c *Client) CreateMessage(req CreateMessageRequest) (*CreateMessageResponse, error) {
	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("error marshaling request: %w", err)
	}

	httpReq, err := http.NewRequest("POST", APIEndpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", c.apiKey)
	httpReq.Header.Set("anthropic-version", APIVersion)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("error sending request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errResp ErrorResponse
		if err := json.Unmarshal(body, &errResp); err != nil {
			return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
		}
		return nil, fmt.Errorf("API error: %s", errResp.Error.Message)
	}

	var msgResp CreateMessageResponse
	if err := json.Unmarshal(body, &msgResp); err != nil {
		return nil, fmt.Errorf("error unmarshaling response: %w", err)
	}

	return &msgResp, nil
}

// Helper functions for creating content blocks

// NewTextContent creates a text content block
func NewTextContent(text string) Content {
	return Content{
		Type: "text",
		Text: &text,
	}
}

// NewToolUseContent creates a tool_use content block (used by Claude)
func NewToolUseContent(id, name string, input map[string]interface{}) Content {
	return Content{
		Type:  "tool_use",
		ID:    &id,
		Name:  &name,
		Input: &input,
	}
}

// NewToolResultContent creates a tool_result content block (sent by user)
func NewToolResultContent(toolUseID, content string, isError bool) Content {
	return Content{
		Type:      "tool_result",
		ToolUseID: &toolUseID,
		Content:   &content,
		IsError:   &isError,
	}
}

// NewUserMessage creates a user message with text content
func NewUserMessage(text string) Message {
	return Message{
		Role:    "user",
		Content: []Content{NewTextContent(text)},
	}
}

// NewUserMessageWithToolResults creates a user message with tool results
func NewUserMessageWithToolResults(results []Content) Message {
	return Message{
		Role:    "user",
		Content: results,
	}
}

// NewAssistantMessage creates an assistant message
func NewAssistantMessage(content []Content) Message {
	return Message{
		Role:    "assistant",
		Content: content,
	}
}
