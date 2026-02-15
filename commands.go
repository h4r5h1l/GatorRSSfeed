package main

import (
	"fmt"
)

type command struct {
	Name string
	Args []string
}

type commands struct {
	handlers map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	if handler, exists := c.handlers[cmd.Name]; exists {
		return handler(s, cmd)
	}
	return fmt.Errorf("unknown command: %s", cmd.Name)
}

func (c *commands) register(name string, handler func(*state, command) error) {
	c.handlers[name] = handler
}

func Commands() *commands {
	cmds := &commands{
		handlers: make(map[string]func(*state, command) error),
	}

	cmds.register("login", login_handler)
	cmds.register("register", register_handler)
	cmds.register("reset", reset_handler)
	cmds.register("users", users_handler)
	cmds.register("agg", agg_handler)
	cmds.register("addfeed", middlewareLoggedIn(add_feed_handler))
	cmds.register("feeds", feeds_handler)
	cmds.register("follow", middlewareLoggedIn(follow_handler))
	cmds.register("following", middlewareLoggedIn(following_handler))
	cmds.register("unfollow", middlewareLoggedIn(unfollow_handler))
	cmds.register("browse", middlewareLoggedIn(browse_handler))
	return cmds
}
