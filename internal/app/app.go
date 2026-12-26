// Package app
package app

import (
	"github.com/ssimon88/ws-chat-backend/pkg/config"
	"github.com/ssimon88/ws-chat-backend/pkg/logger"
)

func Run(cfg *config.Config) {
	log := logger.New(cfg.Logger.Level)
}
