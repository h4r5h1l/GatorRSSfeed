package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"fmt"
	"github.com/google/uuid"
	"html"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/h4r5h1l/GatorRSSfeed/internal/database"
)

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

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "gator")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch feed: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	feed := RSSFeed{}
	err = xml.Unmarshal(body, &feed)
	if err != nil {
		return nil, err
	}

	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)

	for i := range feed.Channel.Item {
		feed.Channel.Item[i].Title = html.UnescapeString(feed.Channel.Item[i].Title)
		feed.Channel.Item[i].Description = html.UnescapeString(feed.Channel.Item[i].Description)
	}

	return &feed, nil
}

func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		if err == sql.ErrNoRows {
			fmt.Printf("no feed found in database\n")
			return nil
		}
		return fmt.Errorf("error getting next feed to fetch: %v", err)
	}

	err = s.db.MarkFeedFetchById(context.Background(), feed.ID)
	if err != nil {
		return fmt.Errorf("error marking feed as fetched: %v", err)
	}

	rssFeed, err := fetchFeed(context.Background(), feed.Url)

	if err != nil {
		return fmt.Errorf("error fetching feed: %v", err)
	}
	if rssFeed != nil {
		for i := range rssFeed.Channel.Item {
			item := rssFeed.Channel.Item[i]
			item.PubDate = html.UnescapeString(item.PubDate)
			pubDate, err := time.Parse(time.RFC1123Z, item.PubDate)
			if err != nil {
				pubDate = time.Now()
			}
			item.PubDate = pubDate.Format(time.RFC3339)
			_, err = s.db.CreatePost(context.Background(), database.CreatePostParams{
				ID:          uuid.New(),
				Title:       item.Title,
				Url:         item.Link,
				Description: item.Description,
				PublishedAt: pubDate,
				FeedID:      feed.ID,
			})
			if err != nil {
				if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
					continue
				}
				fmt.Printf("error creating post: %v\n", err)
			}
		}
	}
	return nil
}

func agg_handler(s *state, cmd command) error {
	if len(cmd.Args) == 0 {
		return fmt.Errorf("missing argument: time_between_reqs")
	}
	time_between_reqs, err := time.ParseDuration(cmd.Args[0])
	if err != nil {
		return fmt.Errorf("invalid duration: %v", err)
	}
	ticker := time.NewTicker(time_between_reqs)
	for ; ; <-ticker.C {
		fmt.Printf("Collecting feeds every %s\n", time_between_reqs)
		err := scrapeFeeds(s)
		if err != nil {
			fmt.Printf("error scraping feeds: %v\n", err)
		}
	}
}

func feeds_handler(s *state, cmd command) error {
	currentUser, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return fmt.Errorf("error getting current user: %v", err)
	}

	feeds, err := s.db.GetAllFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("error getting feeds for user %s: %v", currentUser.Name, err)
	}

	if len(feeds) == 0 {
		fmt.Printf("No feeds found for user %s\n", currentUser.Name)
		return nil
	}

	for _, feed := range feeds {
		fmt.Printf("- %s (%s) by user %s\n", feed.FeedName, feed.FeedUrl, feed.UserName)
	}
	return nil
}
