// Package auth
package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/ssimon88/ws-chat-backend/internal/entity"
	"github.com/ssimon88/ws-chat-backend/internal/repository"
	"github.com/ssimon88/ws-chat-backend/internal/usecase"
	"github.com/ssimon88/ws-chat-backend/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)

type auth struct {
	jwt      jwt.Interface
	userRepo repository.User
}

func New(jwt jwt.Interface, userRepo repository.User) usecase.Auth {
	return &auth{userRepo: userRepo, jwt: jwt}
}

func (a *auth) SignIn(ctx context.Context, username, password string) (string, error) {
	user, err := a.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return "", err
	}

	if user == (entity.User{}) {
		return "", fmt.Errorf("%w: username or password is wrong", entity.ErrNotFound)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", fmt.Errorf("%w: username or password is wrong", entity.ErrNotFound)
	}

	tokenString, err := a.jwt.GenerateToken(user.ID)
	if err != nil {
		return "", fmt.Errorf("%w: failed when generate token", entity.ErrInternalServer)
	}

	return tokenString, nil
}

func (a *auth) SignUp(ctx context.Context, username, password string) error {
	existingUser, err := a.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return err
	}

	if existingUser != (entity.User{}) {
		return fmt.Errorf("%w: username already in use", entity.ErrConflict)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("%w: error when trying to hash password", entity.ErrBadRequest)
	}

	user := entity.User{
		Username:  username,
		Password:  string(hashedPassword),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := a.userRepo.Store(ctx, &user); err != nil {
		return err
	}

	return nil
}
