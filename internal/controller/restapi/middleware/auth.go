// Package middleware
package middleware

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/ssimon88/ws-chat-backend/internal/controller/restapi/response"
	"github.com/ssimon88/ws-chat-backend/internal/entity"
	"github.com/ssimon88/ws-chat-backend/pkg/jwt"
)

func Auth(jwt jwt.Interface) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		parts := strings.Split(ctx.Get("Authorization"), " ")

		if len(parts) != 2 || parts[0] != "Bearer" {
			return response.NewError(ctx, fmt.Errorf("%w: token not found or wrong", entity.ErrUnauthorized))
		}

		id, err := jwt.VerifyToken(parts[1])
		if err != nil {
			return response.NewError(ctx, fmt.Errorf("%w: token invalid", entity.ErrUnauthorized))
		}

		ctx.Locals("userID", id)

		return ctx.Next()
	}
}
