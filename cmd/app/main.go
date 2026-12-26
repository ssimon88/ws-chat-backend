// Package main
package main

import (
	"fmt"
	"log"

	"github.com/ssimon88/ws-chat-backend/pkg/config"
)

func main() {
	cfg, err := config.New("config.yaml")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(cfg.App.Name)
	fmt.Println(cfg.App.Version)
	fmt.Println(cfg.Logger.Level)
}
