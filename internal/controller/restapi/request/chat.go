package request

type ChatCreate struct {
	OppenentID int64 `json:"opponent_id" validate:"required"`
}

type ChatRemove struct {
	ChatID int64 `json:"chat_id" validate:"required"`
}
