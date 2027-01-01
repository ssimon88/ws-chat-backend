// Package repository
package repository

import (
	"context"

	"github.com/ssimon88/ws-chat-backend/internal/entity"
)

type User interface {
	Store(ctx context.Context, user *entity.User) error
	UpdateUsername(ctx context.Context, id int64, username string) error
	UpdatePassword(ctx context.Context, id int64, password string) error
	GetByUsername(ctx context.Context, username string) (entity.User, error)
	GetByID(ctx context.Context, id int64) (entity.User, error)
}

type Chat interface {
	Store(ctx context.Context, userID int64, chat *entity.Chat) error
	Delete(ctx context.Context, id int64) error
	Update(ctx context.Context, chat *entity.Chat) error
	GetByUserID(ctx context.Context, userID int64) ([]entity.Chat, error)

	IsUser(ctx context.Context, id, userID int64) (bool, entity.Chat, error)
}
