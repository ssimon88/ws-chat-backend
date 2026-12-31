package handler

import (
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/ssimon88/ws-chat-backend/internal/controller/restapi/request"
	"github.com/ssimon88/ws-chat-backend/internal/controller/restapi/response"
	"github.com/ssimon88/ws-chat-backend/internal/entity"
	"github.com/ssimon88/ws-chat-backend/internal/usecase"
	"github.com/ssimon88/ws-chat-backend/pkg/logger"
)

type userH struct {
	log         logger.Interface
	validate    *validator.Validate
	userUseCase usecase.User
}

func NewUserHandler(log logger.Interface, validate *validator.Validate, userUseCase usecase.User) *userH {
	return &userH{log: log, validate: validate, userUseCase: userUseCase}
}

func (u *userH) Search(ctx fiber.Ctx) error {
	req := request.UserSearch{}
	if err := ctx.Bind().JSON(&req); err != nil {
		return response.NewError(ctx, entity.ErrBadRequest)
	}

	if err := u.validate.Struct(req); err != nil {
		return response.NewError(ctx, entity.ErrBadRequest)
	}

	user, err := u.userUseCase.Search(ctx, req.Username)
	if err != nil {
		return response.NewError(ctx, err)
	}

	res := response.UserSearch{
		ID:        user.ID,
		Username:  strings.Trim(user.Username, " "),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}

	return response.New(ctx, fiber.StatusOK, res)
}

func (u *userH) Rename(ctx fiber.Ctx) error {
	userID := ctx.Locals("userID").(int64)

	req := request.UserRename{}
	if err := ctx.Bind().JSON(&req); err != nil {
		u.log.Info("%s", err)
		return response.NewError(ctx, entity.ErrBadRequest)
	}

	if err := u.validate.Struct(req); err != nil {
		u.log.Info("%s", err)
		return response.NewError(ctx, entity.ErrBadRequest)
	}

	if err := u.userUseCase.Rename(ctx, userID, req.NewUsername); err != nil {
		u.log.Info("%s", err)
		return response.NewError(ctx, err)
	}

	return response.New(ctx, fiber.StatusOK, nil)
}

func (u *userH) ChangePassword(ctx fiber.Ctx) error {
	userID := ctx.Locals("userID").(int64)
	req := request.UserChangePassword{}
	if err := ctx.Bind().JSON(&req); err != nil {
		u.log.Debug("%s", err)
		return response.NewError(ctx, entity.ErrBadRequest)
	}

	if err := u.validate.Struct(req); err != nil {
		u.log.Debug("%s", err)
		return response.NewError(ctx, entity.ErrBadRequest)
	}

	if err := u.userUseCase.ChangePassword(ctx, userID, req.PreviousPassword, req.NewPassword); err != nil {
		u.log.Debug("%s", err)
		return response.NewError(ctx, err)
	}

	return response.New(ctx, fiber.StatusOK, nil)
}
