// Package handler
package handler

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/ssimon88/ws-chat-backend/internal/controller/restapi/request"
	"github.com/ssimon88/ws-chat-backend/internal/controller/restapi/response"
	"github.com/ssimon88/ws-chat-backend/internal/entity"
	"github.com/ssimon88/ws-chat-backend/internal/usecase"
	"github.com/ssimon88/ws-chat-backend/pkg/logger"
)

type auth struct {
	log      logger.Interface
	validate *validator.Validate

	authUseCase usecase.Auth
}

func NewAuthHandler(log logger.Interface, validate *validator.Validate, authUseCase usecase.Auth) *auth {
	return &auth{validate: validate, authUseCase: authUseCase, log: log}
}

func (a *auth) SignIn(ctx fiber.Ctx) error {
	req := request.SignIn{}
	if err := ctx.Bind().JSON(&req); err != nil {
		a.log.Error("POST - SignIn - Bind.JSON: %v", err)
		return response.NewError(ctx, entity.ErrBadRequest)
	}

	if err := a.validate.Struct(req); err != nil {
		a.log.Error("POST - SignIn - Validate: %v", err)
		return response.NewError(ctx, entity.ErrBadRequest)
	}

	tokenString, err := a.authUseCase.SignIn(ctx, req.Username, req.Password)
	if err != nil {
		a.log.Error("POST - SignIn - UseCase: %v", err)
		return response.NewError(ctx, err)
	}

	return response.New(ctx, fiber.StatusOK, response.SignIn{Token: tokenString})
}

func (a *auth) SingUp(ctx fiber.Ctx) error {
	req := request.SignUp{}
	if err := ctx.Bind().JSON(&req); err != nil {
		a.log.Error("POST - SignUp - Bind.JSON: %v", err)
		return response.NewError(ctx, entity.ErrBadRequest)
	}

	if err := a.validate.Struct(req); err != nil {
		a.log.Error("POST - SignUp - validate: %v", err)
		return response.NewError(ctx, entity.ErrBadRequest)
	}

	if err := a.authUseCase.SignUp(ctx, req.Username, req.Password); err != nil {
		a.log.Error("POST - SignUp - UseCase: %v", err)
		return response.NewError(ctx, err)
	}

	return response.New(ctx, fiber.StatusOK, nil)
}
