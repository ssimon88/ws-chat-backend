package middleware

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/ssimon88/ws-chat-backend/pkg/logger"
)

func Logger(log logger.Interface) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		err := ctx.Next()

		var req strings.Builder
		req.WriteString(ctx.Method())
		req.WriteString(" ")
		req.WriteString(strconv.Itoa(ctx.StatusCode()))
		req.WriteString(" ")
		req.WriteString(ctx.Path())

		log.Info("%s", req.String())

		return err
	}
}
