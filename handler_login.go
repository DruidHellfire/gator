package main

import (
	"context"
	"errors"
	"fmt"
)

// handlerLogin sets the current user in the config file — but only if that
// user actually exists in the database. You can't log into an account that
// was never registered.
func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("login requires a username argument")
	}
	username := cmd.args[0]

	// Verify the user exists; GetUser returns sql.ErrNoRows if not found.
	if _, err := s.db.GetUser(context.Background(), username); err != nil {
		return fmt.Errorf("user %q does not exist", username)
	}

	if err := s.cfg.SetUser(username); err != nil {
		return err
	}

	fmt.Printf("User has been set to %q\n", username)
	return nil
}
