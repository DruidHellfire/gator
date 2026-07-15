package main

import (
	"context"
	"fmt"
)

// handlerReset wipes every user from the database — a development convenience
// for getting back to a blank slate between test runs. (Never in production!)
func handlerReset(s *state, cmd command) error {
	if err := s.db.DeleteUsers(context.Background()); err != nil {
		return fmt.Errorf("couldn't reset users table: %w", err)
	}
	fmt.Println("Database reset successfully")
	return nil
}
