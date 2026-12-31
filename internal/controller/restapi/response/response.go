// Package response
package response

import (
	"errors"

	"github.com/gofiber/fiber/v3"
	"github.com/ssimon88/ws-chat-backend/internal/entity"
)

type response struct {
	Success bool      `json:"success"`
	Data    any       `json:"data,omitempty"`
	Error   httpError `json:"error,omitzero"`
}

type httpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func New(ctx fiber.Ctx, status int, data any) error {
	return ctx.Status(status).JSON(response{
		Success: true,
		Data:    data,
	})
}

func NewError(ctx fiber.Ctx, err error) error {
	httpErr := httpError{
		Code:    fiber.StatusInternalServerError,
		Message: entity.ErrInternalServer.Error(),
	}

	if errors.Is(err, entity.ErrConflict) {
		httpErr.Code = fiber.StatusConflict
		httpErr.Message = err.Error()
	}

	if errors.Is(err, entity.ErrNotFound) {
		httpErr.Code = fiber.StatusNotFound
		httpErr.Message = err.Error()
	}

	if errors.Is(err, entity.ErrBadRequest) {
		httpErr.Code = fiber.StatusBadRequest
		httpErr.Message = err.Error()
	}

	if errors.Is(err, entity.ErrUnauthorized) {
		httpErr.Code = fiber.StatusUnauthorized
		httpErr.Message = err.Error()
	}

	if errors.Is(err, entity.ErrNotAcceptable) {
		httpErr.Code = fiber.StatusNotAcceptable
		httpErr.Message = err.Error()
	}

	return ctx.Status(httpErr.Code).JSON(response{
		Success: false,
		Error:   httpErr,
	})
}
