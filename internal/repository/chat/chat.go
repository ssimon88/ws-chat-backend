// Package chat
package chat

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ssimon88/ws-chat-backend/internal/entity"
	"github.com/ssimon88/ws-chat-backend/internal/repository"
)

type chatRepo struct {
	db *sql.DB
}

func New(db *sql.DB) repository.Chat {
	return &chatRepo{db: db}
}

func (r *chatRepo) Store(ctx context.Context, userID int64, chat *entity.Chat) error {
	query := `
	INSERT INTO chats
	(low_user_id, low_user_id_deleted, high_user_id, high_user_id_deleted, created_at)
	VALUES
	($1, $2, $3, $4, $5)
	ON CONFLICT (low_user_id, high_user_id)
	DO UPDATE SET
	low_user_id_deleted =
	CASE
		WHEN chats.low_user_id = $6 THEN false
		ELSE EXCLUDED.low_user_id_deleted
	END,

	high_user_id_deleted = 
	CASE
		WHEN chats.high_user_id = $6 THEN false
		ELSE EXCLUDED.high_user_id_deleted
	END 
	RETURNING id, low_user_id, low_user_id_deleted, high_user_id, high_user_id_deleted, created_at
	`
	if err := r.db.QueryRowContext(ctx, query,
		chat.LowUserID,
		chat.LowUserIDDeleted,
		chat.HighUserID,
		chat.HighUserIDDeleted,
		chat.CreatedAt,
		userID,
	).Scan(
		&chat.ID,
		&chat.LowUserID,
		&chat.LowUserIDDeleted,
		&chat.HighUserID,
		&chat.HighUserIDDeleted,
		&chat.CreatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.ErrNotFound
		}

		return err
	}

	return nil
}
