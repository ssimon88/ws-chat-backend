package entity

import "time"

type Chat struct {
	ID                int64
	LowUserID         int64
	LowUserIDDeleted  bool
	HighUserID        int64
	HighUserIDDeleted bool
	CreatedAt         time.Time
}
