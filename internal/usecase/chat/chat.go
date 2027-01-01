// Package chat
package chat

import (
	"context"
	"fmt"
	"time"

	"github.com/ssimon88/ws-chat-backend/internal/entity"
	"github.com/ssimon88/ws-chat-backend/internal/repository"
	"github.com/ssimon88/ws-chat-backend/internal/usecase"
)

type chatUC struct {
	userRepo repository.User
	chatRepo repository.Chat
}

func New(userRepository repository.User, chatRepository repository.Chat) usecase.Chat {
	return &chatUC{userRepo: userRepository, chatRepo: chatRepository}
}

func (uc *chatUC) Create(ctx context.Context, userID int64, opponentID int64) (entity.Chat, error) {
	existingUser, err := uc.userRepo.GetByID(ctx, opponentID)
	if err != nil {
		return entity.Chat{}, err
	}

	if existingUser == (entity.User{}) {
		return entity.Chat{}, fmt.Errorf("%w: user not found", entity.ErrNotFound)
	}

	lowUserID := min(userID, opponentID)
	highUserID := max(userID, opponentID)

	if lowUserID == highUserID {
		return entity.Chat{}, fmt.Errorf("%w: low and high user id should not be equal", entity.ErrBadRequest)
	}

	if lowUserID > highUserID {
		return entity.Chat{}, fmt.Errorf("%w: low id should not be greeter than high id", entity.ErrBadRequest)
	}

	chat := entity.Chat{
		LowUserID:         lowUserID,
		LowUserIDDeleted:  false,
		HighUserID:        highUserID,
		HighUserIDDeleted: false,
		CreatedAt:         time.Now(),
	}

	if err := uc.chatRepo.Store(ctx, userID, &chat); err != nil {
		return entity.Chat{}, err
	}

	return chat, nil
}

func (uc *chatUC) Remove(ctx context.Context, userID, chatID int64) error {
	isUser, chat, err := uc.chatRepo.IsUser(ctx, chatID, userID)
	if err != nil {
		return err
	}

	if !isUser {
		return fmt.Errorf("%w: your not user of chat", entity.ErrNotAcceptable)
	}

	if chat.LowUserID == userID {
		chat.LowUserIDDeleted = true
	} else {
		chat.HighUserIDDeleted = true
	}

	if err := uc.chatRepo.Update(ctx, &chat); err != nil {
		return err
	}

	if !chat.LowUserIDDeleted || !chat.HighUserIDDeleted {
		return nil
	}

	if err := uc.chatRepo.Delete(ctx, chat.ID); err != nil {
		return err
	}

	return nil
}

func (uc *chatUC) Get(ctx context.Context, userID int64) ([]entity.Chat, error) {
	chats, err := uc.chatRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	return chats, nil
}
