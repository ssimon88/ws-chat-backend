// Package request
package request

type SignIn struct {
	Username string `json:"username" validate:"required,max=16"`
	Password string `json:"password" validate:"required,max=24"`
}

type SignUp struct {
	Username string `json:"username" validate:"required,min=3,max=16"`
	Password string `json:"password" validate:"required,min=8,max=24"`
}
