package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/h4r5h1l/GatorRSSfeed/internal/config"
	"github.com/h4r5h1l/GatorRSSfeed/internal/database"
	_ "github.com/lib/pq"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Error: no command provided")
		os.Exit(1)
	}
	// Read database URL and current user from config
	cfg, err := config.ReadConfig()
	if err != nil {
		fmt.Printf("Error reading config: %v\n", err)
		return
	}

	// Connect to the database
	db, err := sql.Open("postgres", cfg.DBurl)
	if err != nil {
		fmt.Printf("Error connecting to database: %v\n", err)
		return
	}
	defer db.Close()

	q := database.New(db)

	s := &state{cfg: &cfg, db: q}

	cmds := commands{
		handlers: map[string]func(*state, command) error{
			"login":     login_handler,
			"register":  register_handler,
			"reset":     reset_handler,
			"users":     users_handler,
			"agg":       agg_handler,
			"addfeed":   add_feed_handler,
			"feeds":     feeds_handler,
			"follow":    follow_handler,
			"following": following_handler,
		},
	}

	cmds.register("login", login_handler)
	cmds.register("register", register_handler)
	cmds.register("reset", reset_handler)
	cmds.register("users", users_handler)
	cmds.register("agg", agg_handler)
	cmds.register("addfeed", add_feed_handler)
	cmds.register("feeds", feeds_handler)
	cmds.register("follow", follow_handler)
	cmds.register("following", following_handler)

	args := os.Args[1:]
	cmd := command{
		Name: args[0],
		Args: args[1:],
	}
	if err := cmds.run(s, cmd); err != nil {
		fmt.Printf("Error running command: %v\n", err)
		os.Exit(1)
	}
}
