package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/SongRunqi/agents/internal/api"
	"github.com/SongRunqi/agents/internal/config"
	"github.com/SongRunqi/agents/internal/terminal"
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

	// Print welcome message
	ui.PrintWelcome()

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
			handleCommand(input, ui)
			continue
		}

		// Handle exit
		if input == "exit" || input == "quit" {
			ui.PrintGoodbye()
			break
		}

		// Add user message to history
		conversationHistory = append(conversationHistory, api.Message{
			Role:    "user",
			Content: input,
		})

		// Get response from Claude
		ui.PrintThinking()
		response, err := client.SendMessage(conversationHistory)
		if err != nil {
			ui.PrintError(fmt.Sprintf("Error: %v", err))
			continue
		}

		// Add assistant response to history
		conversationHistory = append(conversationHistory, api.Message{
			Role:    "assistant",
			Content: response,
		})

		// Print response
		ui.PrintAssistant(response)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}
}

func handleCommand(cmd string, ui *terminal.UI) {
	parts := strings.Fields(cmd)
	if len(parts) == 0 {
		return
	}

	switch parts[0] {
	case "/help":
		ui.PrintHelp()
	case "/clear":
		ui.Clear()
	case "/version":
		ui.PrintVersion()
	default:
		ui.PrintError(fmt.Sprintf("Unknown command: %s", parts[0]))
	}
}
