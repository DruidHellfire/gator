package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/DruidHellfire/gator/internal/database"
	"github.com/google/uuid"
)

// handlerAddFeed creates a new feed owned by the currently logged-in user.
// The user is supplied by middlewareLoggedIn. Usage: addfeed <name> <url>
func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 2 {
		return errors.New("addfeed requires two arguments: <name> <url>")
	}
	name := cmd.args[0]
	url := cmd.args[1]

	now := time.Now()
	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		Name:      name,
		Url:       url,
		UserID:    user.ID,
	})
	if err != nil {
		return fmt.Errorf("couldn't create feed: %w", err)
	}

	// Automatically follow the feed we just created, for the current user.
	if _, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: now,
		UpdatedAt: now,
		UserID:    user.ID,
		FeedID:    feed.ID,
	}); err != nil {
		return fmt.Errorf("couldn't follow new feed: %w", err)
	}

	fmt.Println("Feed created successfully:")
	fmt.Printf("  ID:        %s\n", feed.ID)
	fmt.Printf("  CreatedAt: %s\n", feed.CreatedAt)
	fmt.Printf("  UpdatedAt: %s\n", feed.UpdatedAt)
	fmt.Printf("  Name:      %s\n", feed.Name)
	fmt.Printf("  URL:       %s\n", feed.Url)
	fmt.Printf("  UserID:    %s\n", feed.UserID)
	return nil
}
