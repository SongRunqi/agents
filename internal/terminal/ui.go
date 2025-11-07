package terminal

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

const (
	Version = "0.1.0"

	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorPurple = "\033[35m"
	ColorCyan   = "\033[36m"
	ColorWhite  = "\033[37m"
	ColorBold   = "\033[1m"
)

type UI struct{}

func NewUI() *UI {
	return &UI{}
}

func (ui *UI) PrintWelcome() {
	fmt.Printf("%s%s", ColorCyan, ColorBold)
	fmt.Println("╔════════════════════════════════════════╗")
	fmt.Println("║         Yitian - Go Edition           ║")
	fmt.Println("║     AI-Powered Coding Assistant        ║")
	fmt.Println("╚════════════════════════════════════════╝")
	fmt.Printf("%s\n", ColorReset)
	fmt.Printf("%sType /help for commands or 'exit' to quit%s\n\n", ColorWhite, ColorReset)
}

func (ui *UI) PrintGoodbye() {
	fmt.Printf("\n%s%sGoodbye! Happy coding!%s\n", ColorCyan, ColorBold, ColorReset)
}

func (ui *UI) PrintPrompt() {
	fmt.Printf("%s%sYou:%s ", ColorGreen, ColorBold, ColorReset)
}

func (ui *UI) PrintThinking() {
	fmt.Printf("%s%sAssistant:%s Thinking...\n", ColorBlue, ColorBold, ColorReset)
}

func (ui *UI) PrintAssistant(message string) {
	fmt.Printf("\r%s%sAssistant:%s %s\n\n", ColorBlue, ColorBold, ColorReset, message)
}

func (ui *UI) PrintError(message string) {
	fmt.Printf("%s%sError:%s %s\n\n", ColorRed, ColorBold, ColorReset, message)
}

func (ui *UI) PrintHelp() {
	fmt.Printf("\n%s%sAvailable Commands:%s\n", ColorYellow, ColorBold, ColorReset)
	fmt.Println("  /help     - Show this help message")
	fmt.Println("  /clear    - Clear the terminal screen")
	fmt.Println("  /version  - Show version information")
	fmt.Println("  exit/quit - Exit the application")
	fmt.Println()
}

func (ui *UI) PrintVersion() {
	fmt.Printf("\n%s%sYitian Version:%s %s\n", ColorCyan, ColorBold, ColorReset, Version)
	fmt.Printf("%sPowered by Claude API%s\n\n", ColorWhite, ColorReset)
}

func (ui *UI) Clear() {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls")
	} else {
		cmd = exec.Command("clear")
	}
	cmd.Stdout = os.Stdout
	cmd.Run()
}
