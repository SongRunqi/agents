# Yitian - Go Edition

A terminal-based AI-powered coding assistant built in Go, inspired by Claude Code. Yitian provides an interactive command-line interface to interact with Claude AI for coding assistance, file operations, and code execution.

## Features

- **Interactive Terminal Interface**: Clean, colorful CLI for natural conversations with Claude
- **Claude API Integration**: Direct integration with Anthropic's Claude API
- **File Operations**: Read, write, edit, and manage files in your project
- **Code Execution**: Execute code in multiple languages (Python, Node.js, Go, Shell)
- **Configuration Management**: Flexible configuration via environment variables or config files
- **Command System**: Built-in commands for common operations

## Installation

### Prerequisites

- Go 1.21 or higher
- Anthropic API key ([Get one here](https://console.anthropic.com/))

### Build from Source

```bash
# Clone the repository
git clone https://github.com/SongRunqi/agents.git
cd agents

# Install dependencies
go mod download

# Build the binary
go build -o yitian ./cmd/yitian

# Optional: Install globally
go install ./cmd/yitian
```

## Configuration

Yitian needs an Anthropic API key to function. You can provide it in two ways:

### Option 1: Environment Variable (Recommended)

```bash
export ANTHROPIC_API_KEY=your_api_key_here
```

### Option 2: Configuration File

Create a config file at `~/.yitian/config.yaml`:

```yaml
api_key: your_api_key_here
```

## Usage

### Starting Yitian

```bash
# If installed globally
yitian

# Or run directly
./yitian
```

### Interactive Commands

Once Yitian is running, you can use the following commands:

- `/help` - Display available commands
- `/clear` - Clear the terminal screen
- `/version` - Show version information
- `exit` or `quit` - Exit the application

### Example Session

```
╔════════════════════════════════════════╗
║         Yitian - Go Edition           ║
║     AI-Powered Coding Assistant        ║
╚════════════════════════════════════════╝

Type /help for commands or 'exit' to quit

You: How do I create a web server in Go?
Assistant: Thinking...
Assistant: To create a web server in Go, you can use the net/http package...

You: Can you write a simple example?
Assistant: Thinking...
Assistant: Sure! Here's a simple web server example...
```

## Architecture

The project is organized into the following modules:

### Core Modules

- **cmd/yitian**: Main entry point and CLI application
- **internal/api**: Claude API client and request/response handling
- **internal/terminal**: Terminal UI and formatting
- **internal/config**: Configuration management
- **internal/fileops**: File operations (read, write, search)
- **internal/executor**: Code execution engine

### Directory Structure

```
agents/
├── cmd/
│   └── yitian/         # Main application
│       └── main.go
├── internal/
│   ├── api/            # API client
│   │   └── client.go
│   ├── config/         # Configuration
│   │   └── config.go
│   ├── terminal/       # Terminal UI
│   │   └── ui.go
│   ├── fileops/        # File operations
│   │   └── fileops.go
│   └── executor/       # Code execution
│       └── executor.go
├── go.mod
├── go.sum
└── README.md
```

## API Integration

Yitian uses the Anthropic Claude API with the following configuration:

- **Model**: claude-3-5-sonnet-20241022
- **API Version**: 2023-06-01
- **Max Tokens**: 8096
- **Endpoint**: https://api.anthropic.com/v1/messages

## Development

### Running Tests

```bash
go test ./...
```

### Building

```bash
# Build for current platform
go build -o yitian ./cmd/yitian

# Build for specific platforms
GOOS=linux GOARCH=amd64 go build -o yitian-linux-amd64 ./cmd/yitian
GOOS=darwin GOARCH=amd64 go build -o yitian-darwin-amd64 ./cmd/yitian
GOOS=windows GOARCH=amd64 go build -o yitian-windows-amd64.exe ./cmd/yitian
```

### Adding New Features

1. Create a new module in `internal/` if needed
2. Implement your feature with proper error handling
3. Update the main application in `cmd/yitian/main.go` to integrate the feature
4. Add tests for your module
5. Update documentation

## Roadmap

- [ ] Tool calling support for advanced operations
- [ ] Multi-turn conversation with context management
- [ ] File watching and auto-reload
- [ ] Git integration
- [ ] Plugin system
- [ ] Web UI
- [ ] Multi-model support
- [ ] Streaming responses
- [ ] Enhanced code editor integration

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Acknowledgments

- Inspired by [Claude Code](https://github.com/anthropics/claude-code)
- Built with [Anthropic's Claude API](https://www.anthropic.com/api)
- Powered by the Go programming language

## Support

For issues, questions, or contributions, please visit the [GitHub repository](https://github.com/SongRunqi/agents).

## Disclaimer

This is an unofficial implementation and is not affiliated with Anthropic. Please refer to Anthropic's terms of service and usage policies when using the Claude API.
