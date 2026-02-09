package main

import (
	"github.com/h4r5h1l/GatorRSSfeed/internal/config"
	"github.com/h4r5h1l/GatorRSSfeed/internal/database"
)

type state struct {
	db  *database.Queries
	cfg *config.Config
}
