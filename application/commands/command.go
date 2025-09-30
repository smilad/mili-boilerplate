package commands

import (
	"context"
	"fmt"
)

// Command represents a command that can be executed
type Command interface {
	Execute(ctx context.Context) error
	Name() string
	Description() string
}

// CommandHandler handles command execution
type CommandHandler struct {
	commands map[string]Command
}

// NewCommandHandler creates a new command handler
func NewCommandHandler() *CommandHandler {
	return &CommandHandler{
		commands: make(map[string]Command),
	}
}

// Register registers a command
func (h *CommandHandler) Register(cmd Command) {
	h.commands[cmd.Name()] = cmd
}

// Execute executes a command by name
func (h *CommandHandler) Execute(ctx context.Context, name string) error {
	cmd, exists := h.commands[name]
	if !exists {
		return fmt.Errorf("command '%s' not found", name)
	}
	return cmd.Execute(ctx)
}

// List returns all available commands
func (h *CommandHandler) List() map[string]string {
	result := make(map[string]string)
	for name, cmd := range h.commands {
		result[name] = cmd.Description()
	}
	return result
}

// Help returns help information for all commands
func (h *CommandHandler) Help() string {
	help := "Available commands:\n"
	for name, cmd := range h.commands {
		help += fmt.Sprintf("  %s - %s\n", name, cmd.Description())
	}
	return help
}
