package main

import "fmt"

// command is a single parsed CLI invocation: the command name plus whatever
// arguments followed it. For `gator login alice`, name="login", args=["alice"].
type command struct {
	name string
	args []string
}

// commands is the registry: a lookup table from a command name to the function
// that handles it. Every handler shares the same signature so they can all live
// in one map.
type commands struct {
	handlers map[string]func(*state, command) error
}

// register adds (or replaces) the handler for a command name.
func (c *commands) register(name string, f func(*state, command) error) {
	c.handlers[name] = f
}

// run looks up the command by name and executes its handler. If no handler is
// registered for that name, it's an error.
func (c *commands) run(s *state, cmd command) error {
	handler, ok := c.handlers[cmd.name]
	if !ok {
		return fmt.Errorf("unknown command: %s", cmd.name)
	}
	return handler(s, cmd)
}
