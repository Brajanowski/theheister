package command

import (
	"fmt"
	"strings"
)

type Registry struct {
	commands map[string]*Command
}

func NewRegistry() *Registry {
	return &Registry{
		commands: make(map[string]*Command),
	}
}

func (r *Registry) Register(name string, cmd *Command) error {
	if cmd == nil || cmd.Name == "" || cmd.Handler == nil {
		return fmt.Errorf("Invalid command! Command cannot be nil, unnamed or without handler!")
	}

	r.commands[strings.ToLower(name)] = cmd
	return nil
}

func (r *Registry) Get(name string) (*Command) {
	cmd, _ := r.commands[strings.ToLower(name)]
	return cmd
}

func (r *Registry) Exists(name string) bool {
	_, found := r.commands[strings.ToLower(name)]
	return found
}

func (r *Registry) Execute(name string, ctx *Context) error {
	cmd, exists := r.commands[strings.ToLower(name)]
	if !exists {
		return nil
	}

	return cmd.Handler(ctx)
}

func (r *Registry) All() []*Command {
	commands := make([]*Command, 0, len(r.commands))

	for _, cmd := range r.commands {
		commands = append(commands, cmd)
	}

	return commands
}

