package main

import (
	"context"
	"fmt"
)

// handlerFeeds lists every feed in the database along with the user who added it.
func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't list feeds: %w", err)
	}

	for _, feed := range feeds {
		fmt.Printf("* %s\n", feed.FeedName)
		fmt.Printf("    URL:       %s\n", feed.Url)
		fmt.Printf("    Added by:  %s\n", feed.UserName)
	}
	return nil
}
