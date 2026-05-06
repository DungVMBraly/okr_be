package entities

import (
	"time"

	"github.com/google/uuid"
)

type Team struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Description *string    `json:"description"`
	CreatedAt   time.Time  `json:"created_at"`
	CreatedBy   string     `json:"created_by"`
	UpdatedAt   time.Time  `json:"-"`
	UpdatedBy   string     `json:"-"`
	DeletedAt   *time.Time `json:"-"`
}
