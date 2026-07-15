package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/DruidHellfire/gator/internal/database"
	"github.com/google/uuid"
)

// handlerRegister creates a new user in the database and logs them in.
func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("register requires a name argument")
	}
	name := cmd.args[0]

	now := time.Now()
	user, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		Name:      name,
	})
	if err != nil {
		// This fires if the name already exists (violates the UNIQUE constraint).
		return fmt.Errorf("couldn't create user %q: %w", name, err)
	}

	// Log the new user in by recording them in the config file.
	if err := s.cfg.SetUser(user.Name); err != nil {
		return err
	}

	fmt.Printf("User %q created successfully\n", user.Name)
	fmt.Printf("  %+v\n", user) // debug: full user record
	return nil
}
