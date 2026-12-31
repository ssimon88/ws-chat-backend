package request

type UserSearch struct {
	Username string `json:"username" validate:"required,max=16"`
}

type UserRename struct {
	NewUsername string `json:"new_username" validate:"required,min=3,max=16"`
}
