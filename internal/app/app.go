// Package app
package app

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/ssimon88/ws-chat-backend/internal/controller/restapi"
	chatrepository "github.com/ssimon88/ws-chat-backend/internal/repository/chat"
	userrepository "github.com/ssimon88/ws-chat-backend/internal/repository/user"
	authusecase "github.com/ssimon88/ws-chat-backend/internal/usecase/auth"
	chatusecase "github.com/ssimon88/ws-chat-backend/internal/usecase/chat"
	userusecase "github.com/ssimon88/ws-chat-backend/internal/usecase/user"
	"github.com/ssimon88/ws-chat-backend/pkg/config"
	"github.com/ssimon88/ws-chat-backend/pkg/database"
	"github.com/ssimon88/ws-chat-backend/pkg/httpserver"
	"github.com/ssimon88/ws-chat-backend/pkg/jwt"
	"github.com/ssimon88/ws-chat-backend/pkg/logger"
)

func Run(cfg *config.Config) {
	log := logger.New(cfg.Logger.Level)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGKILL, syscall.SIGTERM)
	defer stop()

	db, err := database.New(ctx, log,
		database.WithURL(cfg.Database.URL),
		database.WithIdleTime(cfg.Database.IdleTime),
		database.WithLifetime(cfg.Database.Lifetime),
		database.WithIdleConns(cfg.Database.MaxIdle),
		database.WithMaxConns(cfg.Database.MaxOpen),
		database.WithTimeout(cfg.Database.Timeout),
	)
	if err != nil {
		log.Fatal("%v", err)
		os.Exit(1)
	}

	db.Connect()

	jwtManager := jwt.New(cfg.Token.Secret, cfg.App.Name, cfg.Token.Expires)

	userRepository := userrepository.New(db.DB)
	chatRepository := chatrepository.New(db.DB)

	authUseCase := authusecase.New(jwtManager, userRepository)
	userUseCase := userusecase.New(userRepository)
	chatUseCase := chatusecase.New(userRepository, chatRepository)

	httpServer := httpserver.New(log,
		httpserver.WithName(cfg.App.Name),
		httpserver.WithHost(cfg.HTTPServer.Host),
		httpserver.WithPort(cfg.HTTPServer.Port),
		httpserver.WithShutdownTimeout(cfg.HTTPServer.ShutdownTimeout),
	)

	restapi.New(log, httpServer.App, jwtManager, authUseCase, userUseCase, chatUseCase)

	httpServer.Start()

	select {
	case <-ctx.Done():
		log.Error("app - Run - signal.Notify: %v", context.Cause(ctx))
	case err = <-db.Notify():
		log.Error("app - Run - db.Notify: %v", err)
	case err = <-httpServer.Notify():
		log.Error("app - Run - httpServer.Notify: %v", err)
	}

	if err := db.Disconnect(); err != nil {
		log.Error("app - Run - db.Disconnect: %v", err)
	}

	if err := httpServer.Shutdown(); err != nil {
		log.Error("app - Run - httpServer.Disconnect: %v", err)
	}
}
