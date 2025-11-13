package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/SongRunqi/agents/internal/api"
	"github.com/SongRunqi/agents/internal/config"
	"github.com/SongRunqi/agents/internal/executor"
	"github.com/SongRunqi/agents/internal/fileops"
	"github.com/SongRunqi/agents/internal/terminal"
	"github.com/SongRunqi/agents/internal/tools"
)

const (
	// Maximum number of messages to keep in history (user + assistant pairs)
	// 20 messages = 10 conversation turns
	maxHistoryMessages = 20

	// Maximum number of tool calling iterations per user message
	maxToolIterations = 10

	// System prompt that tells Claude about its capabilities
	systemPrompt = `You are Yitian, a helpful AI coding assistant running in a terminal environment.

You have access to the following tools:
- read_file: Read the contents of files
- write_file: Write or overwrite file contents
- list_files: List files and directories
- find_files: Search for files by pattern
- execute_python: Run Python code
- execute_shell: Execute shell commands
- execute_go: Compile and run Go code
- execute_node: Run Node.js/JavaScript code

Guidelines:
- Always use read_file to examine files before suggesting changes
- Use write_file to create or modify files
- Use execute_python, execute_go, or execute_node to test code
- Use list_files and find_files to explore project structure
- Be cautious with execute_shell - always explain what a command does before running it
- When making changes, explain what you're doing and why
- If you're unsure about a destructive operation, ask for confirmation

Remember: You're a coding assistant, so focus on helping with programming tasks, debugging, and code explanations.`
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize API client
	client := api.NewClient(cfg.APIKey)

	// Initialize terminal UI
	ui := terminal.NewUI()

	// Get current working directory for file operations
	workDir, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting working directory: %v\n", err)
		os.Exit(1)
	}

	// Initialize tool registry
	registry := setupTools(workDir)

	// Print welcome message
	ui.PrintWelcome()
	fmt.Printf("\n✨ Yitian is ready with %d tools at your service!\n", registry.Count())
	fmt.Printf("📁 Working directory: %s\n\n", workDir)

	// Start interactive session
	scanner := bufio.NewScanner(os.Stdin)
	var conversationHistory []api.Message

	for {
		ui.PrintPrompt()

		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())

		if input == "" {
			continue
		}

		// Handle commands
		if strings.HasPrefix(input, "/") {
			handleCommand(input, ui, &conversationHistory)
			continue
		}

		// Handle exit
		if input == "exit" || input == "quit" {
			ui.PrintGoodbye()
			break
		}

		// Add user message to history
		conversationHistory = append(conversationHistory, api.NewUserMessage(input))

		// Execute tool calling loop
		response := handleToolCallingLoop(client, registry, &conversationHistory, ui)

		// Print final response
		if response != "" {
			ui.PrintAssistant(response)
		}

		// Trim conversation history if it exceeds the limit
		conversationHistory = trimHistory(conversationHistory, maxHistoryMessages)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}
}

// setupTools initializes and registers all available tools
func setupTools(workDir string) *tools.Registry {
	registry := tools.NewRegistry()

	// Initialize file operations
	fileOps, err := fileops.New(workDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing file operations: %v\n", err)
		os.Exit(1)
	}
	registry.Register(tools.NewReadFileTool(fileOps))
	registry.Register(tools.NewWriteFileTool(fileOps))
	registry.Register(tools.NewListFilesTool(fileOps))
	registry.Register(tools.NewFindFilesTool(fileOps))

	// Initialize executor with 30 second timeout
	exec := executor.New(workDir, 30*time.Second)
	registry.Register(tools.NewExecutePythonTool(exec))
	registry.Register(tools.NewExecuteShellTool(exec))
	registry.Register(tools.NewExecuteGoTool(exec))
	registry.Register(tools.NewExecuteNodeTool(exec))

	return registry
}

// handleToolCallingLoop executes the tool calling loop until Claude is done
func handleToolCallingLoop(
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
	var finalResponse string

	// Tool calling loop - Claude may need multiple rounds
	for iteration := 0; iteration < maxToolIterations; iteration++ {
		ui.PrintThinking()

		// Call Claude API with tools
		resp, err := client.CreateMessage(api.CreateMessageRequest{
			Model:     api.Model,
			MaxTokens: api.MaxTokens,
			System:    &sys,
			Messages:  *history,
			Tools:     apiTools,
		})

		if err != nil {
			ui.PrintError(fmt.Sprintf("API Error: %v", err))
			return ""
		}

		// Add Claude's response to history
		*history = append(*history, api.NewAssistantMessage(resp.Content))

		// Check stop reason
		if resp.StopReason == "end_turn" || resp.StopReason == "max_tokens" {
			// Claude is done, extract final text response
			for _, content := range resp.Content {
				if content.Type == "text" && content.Text != nil {
					finalResponse += *content.Text
				}
			}
			return finalResponse
		}

		if resp.StopReason == "tool_use" {
			// Claude wants to use tools
			toolResults := make([]api.Content, 0)
			hasToolUse := false

			for _, content := range resp.Content {
				if content.Type == "text" && content.Text != nil {
					// Claude is explaining what it's doing
					fmt.Printf("\n💭 %s\n", *content.Text)
				}

				if content.Type == "tool_use" && content.ID != nil && content.Name != nil && content.Input != nil {
					hasToolUse = true
					toolName := *content.Name
					toolID := *content.ID
					toolInput := *content.Input

					// Print tool execution
					fmt.Printf("🔧 Executing tool: %s\n", toolName)

					// Get tool from registry
					tool, ok := registry.Get(toolName)
					if !ok {
						errorMsg := fmt.Sprintf("Tool not found: %s", toolName)
						ui.PrintError(errorMsg)
						toolResults = append(toolResults, api.NewToolResultContent(
							toolID,
							errorMsg,
							true,
						))
						continue
					}

					// Execute tool
					ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
					result, err := tool.Execute(ctx, toolInput)
					cancel()

					if err != nil {
						errorMsg := fmt.Sprintf("Tool execution failed: %v", err)
						ui.PrintError(errorMsg)
						toolResults = append(toolResults, api.NewToolResultContent(
							toolID,
							errorMsg,
							true,
						))
					} else {
						// Tool succeeded
						fmt.Printf("✅ Tool completed\n")
						toolResults = append(toolResults, api.NewToolResultContent(
							toolID,
							result,
							false,
						))
					}
				}
			}

			if !hasToolUse {
				// No tool use found but stop_reason was tool_use, shouldn't happen
				ui.PrintError("Unexpected: stop_reason was tool_use but no tools were called")
				return finalResponse
			}

			// Add tool results to history
			*history = append(*history, api.NewUserMessageWithToolResults(toolResults))

			// Continue loop to let Claude process the tool results
			continue
		}

		// Unknown stop reason
		ui.PrintError(fmt.Sprintf("Unknown stop_reason: %s", resp.StopReason))
		return finalResponse
	}

	// Max iterations reached
	ui.PrintError(fmt.Sprintf("Warning: Maximum tool calling iterations (%d) reached", maxToolIterations))
	return finalResponse
}

func handleCommand(cmd string, ui *terminal.UI, history *[]api.Message) {
	parts := strings.Fields(cmd)
	if len(parts) == 0 {
		return
	}

	switch parts[0] {
	case "/help":
		ui.PrintHelp()
	case "/clear":
		ui.Clear()
		// Also clear conversation history
		*history = []api.Message{}
		fmt.Println("💭 Conversation history cleared")
	case "/version":
		ui.PrintVersion()
	default:
		ui.PrintError(fmt.Sprintf("Unknown command: %s", parts[0]))
	}
}

// trimHistory keeps only the most recent messages to prevent unbounded growth
// and avoid hitting API token limits
func trimHistory(history []api.Message, maxMessages int) []api.Message {
	if len(history) <= maxMessages {
		return history
	}
	// Keep only the most recent messages
	return history[len(history)-maxMessages:]
}
