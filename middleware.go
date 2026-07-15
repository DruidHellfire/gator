package main

import (
	"context"
	"fmt"

	"github.com/DruidHellfire/gator/internal/database"
)

// middlewareLoggedIn wraps a handler that needs the current user. It looks up
// the logged-in user once, and if that succeeds, calls the inner handler with
// the user already resolved. The result is a plain handler we can register.
//
// This is a higher-order function: it takes a function and returns a function.
func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return fmt.Errorf("couldn't find current user: %w", err)
		}
		return handler(s, cmd, user)
	}
}
