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

func (r *chatRepo) Delete(ctx context.Context, id int64) error {
	query := "DELETE FROM chats WHERE id = $1"

	if _, err := r.db.ExecContext(ctx, query, id); err != nil {
		return err
	}

	return nil
}

func (r *chatRepo) IsUser(ctx context.Context, id, userID int64) (bool, entity.Chat, error) {
	query := `
	SELECT id, low_user_id, low_user_id_deleted, high_user_id, high_user_id_deleted, created_at
	FROM chats 
	WHERE 
	(id = $1 AND low_user_id = $2)
	OR
	(id = $1 AND high_user_id = $2)
	`

	chat := entity.Chat{}
	if err := r.db.QueryRowContext(ctx, query, id, userID).Scan(
		&chat.ID,
		&chat.LowUserID,
		&chat.LowUserIDDeleted,
		&chat.HighUserID,
		&chat.HighUserIDDeleted,
		&chat.CreatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, entity.Chat{}, nil
		}

		return false, entity.Chat{}, err
	}

	return true, chat, nil
}

func (r *chatRepo) Update(ctx context.Context, chat *entity.Chat) error {
	query := `
	UPDATE chats 
	SET low_user_id_deleted = $2, high_user_id_deleted = $3 
	WHERE id = $1`

	if _, err := r.db.ExecContext(ctx, query,
		chat.ID,
		chat.LowUserIDDeleted,
		chat.HighUserIDDeleted); err != nil {
		return err
	}

	return nil
}

func (r *chatRepo) GetByUserID(ctx context.Context, userID int64) ([]entity.Chat, error) {
	query := `
	SELECT 
	id, low_user_id, low_user_id_deleted, high_user_id, high_user_id_deleted, created_at
	FROM chats
	WHERE 
	(low_user_id = $1 AND NOT low_user_id_deleted)
	OR
	(high_user_id = $1 AND NOT high_user_id_deleted)
	`

	chats := []entity.Chat{}
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		chat := entity.Chat{}
		if err := rows.Scan(
			&chat.ID,
			&chat.LowUserID,
			&chat.LowUserIDDeleted,
			&chat.HighUserID,
			&chat.HighUserIDDeleted,
			&chat.CreatedAt,
		); err != nil {
			return nil, err
		}

		chats = append(chats, chat)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return chats, nil
}
