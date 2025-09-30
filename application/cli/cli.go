package cli

import (
	"context"
	"fmt"

	"clean-arch/application/commands"
	"clean-arch/pkg/config"
)

// CLI handles command line interface
type CLI struct {
	config         *config.Config
	commandHandler *commands.CommandHandler
}

// NewCLI creates a new CLI instance
func NewCLI(cfg *config.Config, commandHandler *commands.CommandHandler) *CLI {
	return &CLI{
		config:         cfg,
		commandHandler: commandHandler,
	}
}

// Run runs the CLI with the given arguments
func (c *CLI) Run(ctx context.Context, args []string) error {
	if len(args) < 2 {
		c.showHelp()
		return nil
	}

	command := args[1]

	// Handle help command
	if command == "help" || command == "-h" || command == "--help" {
		c.showHelp()
		return nil
	}

	// Handle list command
	if command == "list" {
		c.listCommands()
		return nil
	}

	// Execute the command
	if err := c.commandHandler.Execute(ctx, command); err != nil {
		fmt.Printf("Error executing command '%s': %v\n", command, err)
		return err
	}

	return nil
}

// showHelp shows help information
func (c *CLI) showHelp() {
	fmt.Println("Clean Architecture CLI")
	fmt.Println("Usage: go run cmd/main.go <command> [options]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println(c.commandHandler.Help())
	fmt.Println("  help, -h, --help  - Show this help message")
	fmt.Println("  list              - List all available commands")
}

// listCommands lists all available commands
func (c *CLI) listCommands() {
	fmt.Println("Available commands:")
	cmdList := c.commandHandler.List()
	for name, description := range cmdList {
		fmt.Printf("  %s - %s\n", name, description)
	}
}
