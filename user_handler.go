package main

import (
	"fmt"
)

func login(s *state, cmd command) error {
	if len(cmd.Args) < 1 {
		return fmt.Errorf("username argument is required")
	}
	username := cmd.Args[0]

	if err := s.cfg.SetUser(username); err != nil {
		return err
	}
	fmt.Printf("User set to %s\n", username)
	return nil
}
