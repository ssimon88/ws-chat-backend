// Package jwt
package jwt

import (
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Interface interface {
	GenerateToken(userID int64) (string, error)
	VerifyToken(tokenString string) (int64, error)
}

type jwtManager struct {
	secret  string
	iss     string
	expires int // second
}

func New(secret, issued string, expires int) Interface {
	return &jwtManager{
		secret:  secret,
		iss:     issued,
		expires: expires,
	}
}

func (j *jwtManager) GenerateToken(userID int64) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(userID, 10),
		Issuer:    j.iss,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(j.expires) * time.Second)),
	},
	)

	tokenString, err := token.SignedString([]byte(j.secret))
	if err != nil {
		return "", err
	}

	return tokenString, err
}

func (j *jwtManager) VerifyToken(tokenString string) (int64, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		return []byte(j.secret), nil
	},
		jwt.WithIssuer(j.iss),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return 0, err
	}

	sub, err := token.Claims.GetSubject()
	if err != nil {
		return 0, nil
	}

	userID, err := strconv.ParseInt(sub, 10, 64)
	if err != nil {
		return 0, nil
	}

	return userID, nil
}
