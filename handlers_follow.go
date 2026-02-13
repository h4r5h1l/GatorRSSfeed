package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/h4r5h1l/GatorRSSfeed/internal/database"
)

func follow_handler(s *state, cmd command) error {
	if len(cmd.Args) < 1 {
		return fmt.Errorf("feed ID argument is required")
	}
	url := cmd.Args[0]

	currentUser, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return fmt.Errorf("error getting current user: %v", err)
	}

	feed, err := s.db.GetFeedByUrl(context.Background(), url)
	if err != nil {
		return fmt.Errorf("error getting feed by URL: %v", err)
	}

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

	log.Printf("User %s is now following feed %s", currentUser.Name, feed.Name)
	return nil
}

func following_handler(s *state, cmd command) error {
	currentUser, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
	if err != nil {
		return fmt.Errorf("error getting current user: %v", err)
	}

	feedFollows, err := s.db.GetFeedFollowsForUser(context.Background(), currentUser.ID)
	if err != nil {
		return fmt.Errorf("error getting feed follows for user %s: %v", currentUser.Name, err)
	}

	if len(feedFollows) == 0 {
		fmt.Printf("User %s is not following any feeds\n", currentUser.Name)
		return nil
	}

	for _, feedFollow := range feedFollows {
		fmt.Printf("- %s (%s) by user %s\n", feedFollow.FeedName, feedFollow.FeedID, feedFollow.UserName)
	}
	return nil
}
