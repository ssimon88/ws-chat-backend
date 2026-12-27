// Package usecase
package usecase

import "context"

type Auth interface {
	SignIn(ctx context.Context, username, password string) (string, error)
	SignUp(ctx context.Context, username, password string) error
}
