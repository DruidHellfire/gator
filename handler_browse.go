package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/DruidHellfire/gator/internal/database"
)

// handlerBrowse prints the most recent posts from the feeds the current user
// follows. It takes an optional limit argument (default 2).
// Usage: browse [limit]
func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	if len(cmd.args) >= 1 {
		n, err := strconv.Atoi(cmd.args[0])
		if err != nil {
			return fmt.Errorf("invalid limit %q: %w", cmd.args[0], err)
		}
		limit = n
	}

	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return fmt.Errorf("couldn't get posts: %w", err)
	}

	fmt.Printf("Showing %d posts for %s:\n\n", len(posts), user.Name)
	for _, post := range posts {
		published := "unknown"
		if post.PublishedAt.Valid {
			published = post.PublishedAt.Time.Format("Mon Jan 2, 2006")
		}
		fmt.Printf("%s (%s)\n", post.Title, published)
		fmt.Printf("  %s\n", post.Url)
		if post.Description.Valid {
			fmt.Printf("  %s\n", post.Description.String)
		}
		fmt.Println()
	}
	return nil
}
