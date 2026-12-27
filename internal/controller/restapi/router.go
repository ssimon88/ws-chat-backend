// Package restapi
package restapi

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/ssimon88/ws-chat-backend/internal/controller/restapi/handler"
	"github.com/ssimon88/ws-chat-backend/internal/usecase"
	"github.com/ssimon88/ws-chat-backend/pkg/logger"
)

func New(log logger.Interface, app *fiber.App, authUseCase usecase.Auth) {
	validate := validator.New()

	authHandler := handler.NewAuthHandler(log, validate, authUseCase)

	apiGroup := app.Group("/api")

	authGroup := apiGroup.Group("/auth")
	authGroup.Post("/sign-in", authHandler.SignIn)
	authGroup.Post("/sign-up", authHandler.SingUp)
}
