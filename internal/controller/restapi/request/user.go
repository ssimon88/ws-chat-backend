package request

type UserSearch struct {
	Username string `json:"username" validate:"required,max=24"`
}
