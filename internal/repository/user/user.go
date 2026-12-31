// Package user
package user

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ssimon88/ws-chat-backend/internal/entity"
	"github.com/ssimon88/ws-chat-backend/internal/repository"
)

type user struct {
	db *sql.DB
}

func New(db *sql.DB) repository.User {
	return &user{db: db}
}

func (u *user) Store(ctx context.Context, user *entity.User) error {
	query := "INSERT INTO users (username, password, created_at, updated_at) VALUES ($1, $2, $3, $4)"

	if _, err := u.db.ExecContext(ctx, query,
		user.Username, user.Password, user.CreatedAt, user.UpdatedAt); err != nil {
		return err
	}

	return nil
}

func (u *user) UpdateUsername(ctx context.Context, id int64, username string) error {
	query := "UPDATE users SET username = $2 WHERE id = $1"

	if _, err := u.db.ExecContext(ctx, query, id, username); err != nil {
		return err
	}

	return nil
}

func (u *user) UpdatePassword(ctx context.Context, id int64, password string) error {
	query := "UPDATE users SET password = $2 WHERE id = $1"

	if _, err := u.db.ExecContext(ctx, query, id, password); err != nil {
		return err
	}

	return nil
}

func (u *user) GetByUsername(ctx context.Context, username string) (entity.User, error) {
	query := "SELECT id, username, password, created_at, updated_at FROM users WHERE username = $1"

	var user entity.User
	if err := u.db.QueryRowContext(ctx, query, username).Scan(
		&user.ID,
		&user.Username,
		&user.Password,
		&user.CreatedAt,
		&user.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.User{}, nil
		}

		return entity.User{}, err
	}

	return user, nil
}

func (u *user) GetByID(ctx context.Context, id int64) (entity.User, error) {
	query := "SELECT id, username, password, created_at, updated_at FROM users WHERE id = $1"

	var user entity.User
	if err := u.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Username,
		&user.Password,
		&user.CreatedAt,
		&user.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return entity.User{}, nil
		}

		return entity.User{}, err
	}

	return user, nil
}
