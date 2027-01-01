// Package restapi
package restapi

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/ssimon88/ws-chat-backend/internal/controller/restapi/handler"
	"github.com/ssimon88/ws-chat-backend/internal/controller/restapi/middleware"
	"github.com/ssimon88/ws-chat-backend/internal/usecase"
	"github.com/ssimon88/ws-chat-backend/pkg/jwt"
	"github.com/ssimon88/ws-chat-backend/pkg/logger"
)

func New(log logger.Interface, app *fiber.App, jwt jwt.Interface, authUseCase usecase.Auth, userUseCase usecase.User, chatUseCase usecase.Chat) {
	validate := validator.New()

	authHandler := handler.NewAuthHandler(log, validate, authUseCase)
	userHandler := handler.NewUserHandler(log, validate, userUseCase)
	chatHandler := handler.NewChatHandler(log, validate, chatUseCase)

	apiGroup := app.Group("/api", middleware.Logger(log))

	authGroup := apiGroup.Group("/auth")
	authGroup.Post("/sign-in", authHandler.SignIn)
	authGroup.Post("/sign-up", authHandler.SingUp)

	protected := apiGroup.Group("", middleware.Auth(jwt))

	userGroup := protected.Group("/users")
	userGroup.Post("/search", userHandler.Search)
	userGroup.Post("/rename", userHandler.Rename)
	userGroup.Post("/change/password", userHandler.ChangePassword)

	chatGroup := protected.Group("/chats")
	chatGroup.Get("", chatHandler.Get)
	chatGroup.Post("/open", chatHandler.Open)
	chatGroup.Post("/remove", chatHandler.Remove)
}
