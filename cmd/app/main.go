// Package main
package main

import (
	"log"

	"github.com/ssimon88/ws-chat-backend/internal/app"
	"github.com/ssimon88/ws-chat-backend/pkg/config"
)

func main() {
	cfg, err := config.New("config.yaml")
	if err != nil {
		log.Fatal(err)
	}

	app.Run(cfg)
}
