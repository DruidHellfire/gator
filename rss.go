package main

import (
	"context"
	"encoding/xml"
	"html"
	"io"
	"net/http"
)

// RSSFeed mirrors the parts of an RSS document we care about.
// The `xml:"..."` tags map XML element names to struct fields, exactly like
// json tags do for JSON.
type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

// fetchFeed retrieves and parses the RSS feed at feedURL.
func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	// Build a GET request tied to the context (so it can be cancelled/timed out).
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, err
	}
	// Identify ourselves politely to the server.
	req.Header.Set("User-Agent", "gator")

	// Send the request.
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Read the whole response body.
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Decode the XML into our struct.
	var feed RSSFeed
	if err := xml.Unmarshal(data, &feed); err != nil {
		return nil, err
	}

	// Decode escaped HTML entities (e.g. &ldquo; -> ") in the text fields.
	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
	for i := range feed.Channel.Item {
		feed.Channel.Item[i].Title = html.UnescapeString(feed.Channel.Item[i].Title)
		feed.Channel.Item[i].Description = html.UnescapeString(feed.Channel.Item[i].Description)
	}

	return &feed, nil
}
