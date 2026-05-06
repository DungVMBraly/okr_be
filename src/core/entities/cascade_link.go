package entities

import (
	"time"

	"github.com/google/uuid"
)

type CascadeLink struct {
	ID                 uuid.UUID `json:"id"`
	TeamObjectiveID    uuid.UUID `json:"team_objective_id"`
	CompanyKRID        uuid.UUID `json:"company_kr_id"`
	CompanyKRTitle     string    `json:"company_kr_title,omitempty"`
	CompanyObjectiveID uuid.UUID `json:"company_objective_id,omitempty"` // derived from KR's parent objective
	CompanyObjTitle    string    `json:"company_obj_title,omitempty"`
	CompanyProgress    float64   `json:"company_progress,omitempty"` // KR current progress
	CreatedAt          time.Time `json:"created_at"`
	CreatedBy          string    `json:"created_by"`
}
