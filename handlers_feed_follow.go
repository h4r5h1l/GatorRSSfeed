package main

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/h4r5h1l/GatorRSSfeed/internal/database"
)

func middlewareLoggedIn(inner func(s *state, cmd command, currentUser database.User) error) func(s *state, cmd command) error {
	return func(s *state, cmd command) error {
		currentUser, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return fmt.Errorf("error getting current user: %v", err)
		}
		return inner(s, cmd, currentUser)
	}
}

func add_feed_handler(s *state, cmd command, currentUser database.User) error {
	if len(cmd.Args) < 2 {
		return fmt.Errorf("feed name and URL arguments are required")
	}
	feedName := cmd.Args[0]
	feedURL := cmd.Args[1]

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

func follow_handler(s *state, cmd command, currentUser database.User) error {
	if len(cmd.Args) < 1 {
		return fmt.Errorf("feed ID argument is required")
	}
	url := cmd.Args[0]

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

func following_handler(s *state, cmd command, currentUser database.User) error {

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

func unfollow_handler(s *state, cmd command, currentUser database.User) error {
	if len(cmd.Args) < 1 {
		return fmt.Errorf("feed URL argument is required")
	}
	url := cmd.Args[0]

	feed, err := s.db.GetFeedByUrl(context.Background(), url)
	if err != nil {
		return fmt.Errorf("error getting feed by URL: %v", err)
	}

	err = s.db.DeleteFeedFollowByUserAndFeedId(context.Background(), database.DeleteFeedFollowByUserAndFeedIdParams{
		UserID: currentUser.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		return fmt.Errorf("error unfollowing feed: %v", err)
	}

	log.Printf("User %s has unfollowed feed %s", currentUser.Name, feed.Name)
	return nil
}

func browse_handler(s *state, cmd command, currentUser database.User) error {
	limit := 2
	if len(cmd.Args) > 0 {
		val, err := strconv.Atoi(cmd.Args[0])
		if err != nil {
			return fmt.Errorf("invalid number of posts: %v", err)
		}
		limit = val
	}
	posts, err := s.db.GetPostsForUserById(context.Background(), database.GetPostsForUserByIdParams{
		UserID: currentUser.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		return fmt.Errorf("error getting posts: %v", err)
	}
	for _, post := range posts {
		fmt.Printf("- %s:\n %s on %s\n", post.Title, post.Description, post.PublishedAt)
	}
	return nil
}
