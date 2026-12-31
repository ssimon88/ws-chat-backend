// Package user
package user

import (
	"context"
	"fmt"

	"github.com/ssimon88/ws-chat-backend/internal/entity"
	"github.com/ssimon88/ws-chat-backend/internal/repository"
	"github.com/ssimon88/ws-chat-backend/internal/usecase"
	"golang.org/x/crypto/bcrypt"
)

type userUC struct {
	userRepo repository.User
}

func New(userRepository repository.User) usecase.User {
	return &userUC{userRepo: userRepository}
}

func (u *userUC) Search(ctx context.Context, username string) (entity.User, error) {
	user, err := u.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return entity.User{}, err
	}

	if user == (entity.User{}) {
		return entity.User{}, fmt.Errorf("%w: username not found", entity.ErrNotFound)
	}

	return user, nil
}

func (u *userUC) Rename(ctx context.Context, id int64, newUsername string) error {
	existingUser, err := u.userRepo.GetByUsername(ctx, newUsername)
	if err != nil {
		return err
	}

	if existingUser != (entity.User{}) {
		return fmt.Errorf("%w: username has taken", entity.ErrConflict)
	}

	user, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if user == (entity.User{}) {
		return fmt.Errorf("%w: user not found", entity.ErrNotFound)
	}

	if user.Username == newUsername {
		return nil
	}

	if err := u.userRepo.UpdateUsername(ctx, user.ID, newUsername); err != nil {
		return err
	}

	return nil
}

func (u *userUC) ChangePassword(ctx context.Context, id int64, prePassword, newPassword string) error {
	user, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if user == (entity.User{}) {
		return fmt.Errorf("%w: user not found", entity.ErrNotFound)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(prePassword)); err != nil {
		return fmt.Errorf("%w: previous password not matched", entity.ErrBadRequest)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("%w: error when trying to hash password", entity.ErrBadRequest)
	}

	if err := u.userRepo.UpdatePassword(ctx, user.ID, string(hashedPassword)); err != nil {
		return err
	}

	return nil
}
