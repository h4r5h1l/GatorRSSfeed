package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/h4r5h1l/GatorRSSfeed/internal/database"
)

func register_handler(s *state, cmd command) error {
	if len(cmd.Args) < 1 {
		return fmt.Errorf("username argument is required")
	}
	if _, err := s.db.GetUser(context.Background(), cmd.Args[0]); err == nil {
		return fmt.Errorf("user %s already exists", cmd.Args[0])
	}
	username := cmd.Args[0]

	// check if user already exists
	_, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      username,
	})

	if err != nil {
		return fmt.Errorf("error creating user: %v", err)
	}

	if err := s.cfg.SetUser(username); err != nil {
		return err
	}

	log.Printf("User %s registered successfully", username)
	return nil
}
