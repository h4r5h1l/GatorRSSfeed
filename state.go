package main

import (
	"context"
	"fmt"
	"github.com/h4r5h1l/GatorRSSfeed/internal/config"
	"github.com/h4r5h1l/GatorRSSfeed/internal/database"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}

func login_handler(s *state, cmd command) error {
	if len(cmd.Args) < 1 {
		return fmt.Errorf("username argument is required")
	}
	username := cmd.Args[0]

	// verify user exists
	if _, err := s.db.GetUser(context.Background(), username); err != nil {
		return fmt.Errorf("user %s does not exist", username)
	}

	if err := s.cfg.SetUser(username); err != nil {
		return err
	}
	fmt.Printf("User set to %s\n", username)
	return nil
}

func reset_handler(s *state, cmd command) error {
	if err := s.db.DeleteAllUsers(context.Background()); err != nil {
		return fmt.Errorf("error deleting all users: %v", err)
	}
	return nil
}

func users_handler(s *state, cmd command) error {
	users, err := s.db.GetAllUsers(context.Background())
	if err != nil {
		return fmt.Errorf("error getting all users: %v", err)
	}
	for _, user := range users {
		if user.Name == s.cfg.CurrentUserName {
			fmt.Printf("* %s (current)\n", user.Name)
		} else {
			fmt.Printf("* %s\n", user.Name)
		}
	}
	return nil
}
