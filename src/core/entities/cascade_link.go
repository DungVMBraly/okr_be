package entities

import (
	"time"

	"github.com/google/uuid"
)

type CascadeLink struct {
	ID                 uuid.UUID `json:"id"`
	TeamObjectiveID    uuid.UUID `json:"team_objective_id"`
	CompanyObjectiveID uuid.UUID `json:"company_objective_id"`
	CompanyTitle       string    `json:"company_title,omitempty"`
	CompanyProgress    float64   `json:"company_progress,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	CreatedBy          string    `json:"created_by"`
}
