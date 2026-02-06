package main

import (
	"fmt"
	"github.com/h4r5h1l/GatorRSSfeed/internal/config"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Error: no command provided")
		os.Exit(1)
	}
	cfg, err := config.ReadConfig()
	if err != nil {
		fmt.Printf("Error reading config: %v\n", err)
		return
	}
	s := &state{cfg: &cfg}

	cmds := commands{
		handlers: map[string]func(*state, command) error{
			"login": login,
		},
	}

	cmds.register("login", login)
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
