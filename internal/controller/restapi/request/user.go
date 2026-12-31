package request

type UserSearch struct {
	Username string `json:"username" validate:"required,max=16"`
}

type UserRename struct {
	NewUsername string `json:"new_username" validate:"required,min=3,max=16"`
}

type UserChangePassword struct {
	PreviousPassword string `json:"previous_password" validate:"required,max=24"`
	NewPassword      string `json:"new_password" validate:"required,min=8,max=24"`
}
