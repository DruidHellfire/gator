package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/DruidHellfire/gator/internal/database"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

// handlerAgg runs the aggregator as a long-running loop, fetching the next feed
// due for a refresh once every time_between_reqs. Usage: agg <time_between_reqs>
// (e.g. "agg 1m"). Stop it with Ctrl+C.
func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return errors.New("agg requires a duration argument (e.g. 1s, 1m, 1h)")
	}

	timeBetweenRequests, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return fmt.Errorf("invalid duration %q: %w", cmd.args[0], err)
	}

	fmt.Printf("Collecting feeds every %s\n", timeBetweenRequests)

	// Run immediately, then once per tick.
	ticker := time.NewTicker(timeBetweenRequests)
	for ; ; <-ticker.C {
		if err := scrapeFeeds(s); err != nil {
			// Log and keep going — one bad feed shouldn't kill the loop.
			fmt.Fprintf(os.Stderr, "error scraping feeds: %v\n", err)
		}
	}
}

// scrapeFeeds fetches the single feed that is most overdue for a refresh,
// marks it fetched, and saves its posts to the database.
func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("couldn't get next feed to fetch: %w", err)
	}

	if err := s.db.MarkFeedFetched(context.Background(), feed.ID); err != nil {
		return fmt.Errorf("couldn't mark feed %q fetched: %w", feed.Name, err)
	}

	rssFeed, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		return fmt.Errorf("couldn't fetch feed %q: %w", feed.Name, err)
	}

	fmt.Printf("Collecting feed %q...\n", feed.Name)
	savedCount := 0
	for _, item := range rssFeed.Channel.Item {
		now := time.Now()
		_, err := s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   now,
			UpdatedAt:   now,
			Title:       item.Title,
			Url:         item.Link,
			Description: nullString(item.Description),
			PublishedAt: parsePublishedAt(item.PubDate),
			FeedID:      feed.ID,
		})
		if err != nil {
			// A duplicate URL means we've already stored this post — expected, skip it.
			var pqErr *pq.Error
			if errors.As(err, &pqErr) && pqErr.Code == "23505" {
				continue
			}
			fmt.Fprintf(os.Stderr, "couldn't save post %q: %v\n", item.Title, err)
			continue
		}
		savedCount++
	}
	fmt.Printf("  saved %d new posts (of %d in feed)\n", savedCount, len(rssFeed.Channel.Item))
	return nil
}

// nullString wraps a plain string as a sql.NullString, treating "" as NULL.
func nullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

// parsePublishedAt tries several common RSS/Atom date layouts. If none match,
// it returns an invalid (NULL) time rather than failing the whole scrape.
func parsePublishedAt(raw string) sql.NullTime {
	if raw == "" {
		return sql.NullTime{}
	}
	layouts := []string{
		time.RFC1123Z, // "Mon, 02 Jan 2006 15:04:05 -0700"
		time.RFC1123,  // "Mon, 02 Jan 2006 15:04:05 MST"
		time.RFC822Z,
		time.RFC822,
		time.RFC3339, // atom-style "2006-01-02T15:04:05Z07:00"
		"2006-01-02T15:04:05Z0700",
		"2006-01-02 15:04:05",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return sql.NullTime{Time: t, Valid: true}
		}
	}
	return sql.NullTime{} // couldn't parse — leave it NULL
}
