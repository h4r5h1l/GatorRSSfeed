package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/h4r5h1l/GatorRSSfeed/internal/database"
)

func agg_handler(s *state, cmd command) error {
	feed, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	if err != nil {
		return fmt.Errorf("error fetching feed: %v", err)
	}
	fmt.Printf("Feed struct: %+v\n", feed)
	return nil
}

func add_feed_handler(s *state, cmd command) error {
	if len(cmd.Args) < 2 {
		return fmt.Errorf("feed name and URL arguments are required")
	}
	feedName := cmd.Args[0]
	feedURL := cmd.Args[1]

	currentUser, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return fmt.Errorf("error getting current user: %v", err)
	}

	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      feedName,
		Url:       feedURL,
		UserID:    currentUser.ID,
	})
	if err != nil {
		return fmt.Errorf("error creating feed: %v", err)
	}

	//automatically create a feed follow record for the current user when they add a feed

	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    currentUser.ID,
		FeedID:    feed.ID,
	})
	if err != nil {
		return fmt.Errorf("error following feed: %v", err)
	}

	log.Printf("Feed %s added successfully for user %s", feedName, currentUser.Name)
	return nil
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
