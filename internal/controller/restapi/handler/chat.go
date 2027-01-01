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

type chatH struct {
	log         logger.Interface
	validate    *validator.Validate
	chatUsecase usecase.Chat
}

func NewChatHandler(log logger.Interface, validate *validator.Validate, chatUsecase usecase.Chat) *chatH {
	return &chatH{
		log:         log,
		validate:    validate,
		chatUsecase: chatUsecase,
	}
}

func (h *chatH) Open(ctx fiber.Ctx) error {
	userID := ctx.Locals("userID").(int64)

	req := request.ChatCreate{}
	if err := ctx.Bind().JSON(&req); err != nil {
		h.log.Debug(err.Error())
		return response.NewError(ctx, entity.ErrBadRequest)
	}

	if err := h.validate.Struct(req); err != nil {
		h.log.Debug(err.Error())
		return response.NewError(ctx, entity.ErrBadRequest)
	}

	chat, err := h.chatUsecase.Create(ctx, userID, req.OppenentID)
	if err != nil {
		h.log.Debug(err.Error())
		return response.NewError(ctx, err)
	}

	return response.New(ctx, fiber.StatusOK, chat)
}

func (h *chatH) Remove(ctx fiber.Ctx) error {
	userID := ctx.Locals("userID").(int64)

	req := request.ChatRemove{}
	if err := ctx.Bind().JSON(&req); err != nil {
		h.log.Debug(err.Error())
		return response.NewError(ctx, entity.ErrBadRequest)
	}

	if err := h.validate.Struct(req); err != nil {
		h.log.Debug(err.Error())
		return response.NewError(ctx, entity.ErrBadRequest)
	}

	if err := h.chatUsecase.Remove(ctx, userID, req.ChatID); err != nil {
		h.log.Debug(err.Error())
		return response.NewError(ctx, err)
	}

	return response.New(ctx, fiber.StatusOK, nil)
}

func (h *chatH) Get(ctx fiber.Ctx) error {
	userID := ctx.Locals("userID").(int64)

	chats, err := h.chatUsecase.Get(ctx, userID)
	if err != nil {
		h.log.Debug(err.Error())
		return response.NewError(ctx, err)
	}

	return response.New(ctx, fiber.StatusOK, chats)
}
