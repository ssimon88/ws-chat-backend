package request

type ChatCreate struct {
	OppenentID int64 `json:"opponent_id" validate:"required"`
}
