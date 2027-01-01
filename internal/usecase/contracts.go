// Package usecase
package usecase

import (
	"context"

	"github.com/ssimon88/ws-chat-backend/internal/entity"
)

type Auth interface {
	SignIn(ctx context.Context, username, password string) (string, error)
	SignUp(ctx context.Context, username, password string) error
}

type User interface {
	Search(ctx context.Context, username string) (entity.User, error)
	Rename(ctx context.Context, id int64, newUsername string) error
	ChangePassword(ctx context.Context, id int64, prePassword, newPassword string) error
}

type Chat interface {
	Create(ctx context.Context, userID int64, oppenentID int64) (entity.Chat, error)
	Remove(ctx context.Context, userID, chatID int64) error
	Get(ctx context.Context, userID int64) ([]entity.Chat, error)
}
