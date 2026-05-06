package entities

import (
	"time"

	"github.com/google/uuid"
)

type KRAssignee struct {
	ID        uuid.UUID `json:"id"`
	KrID      uuid.UUID `json:"kr_id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
	CreatedBy string    `json:"created_by"`
}
