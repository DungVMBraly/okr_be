package entities

import (
	"time"

	"github.com/google/uuid"
)

type ObjectiveAssignee struct {
	ID          uuid.UUID `json:"id"`
	ObjectiveID uuid.UUID `json:"objective_id"`
	Username    string    `json:"username"`
	CreatedAt   time.Time `json:"created_at"`
	CreatedBy   string    `json:"created_by"`
}
