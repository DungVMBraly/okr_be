package entities

import (
	"time"

	"github.com/google/uuid"
)

type CommittedTeamKR struct {
	ID              uuid.UUID `json:"id"`
	Title           string    `json:"title"`
	OwnerUsername   string    `json:"owner_username"`
	CurrentProgress int       `json:"current_progress"`
}

type CommittedTeamObjective struct {
	ID            uuid.UUID          `json:"id"`
	Title         string             `json:"title"`
	TeamID        uuid.UUID          `json:"team_id"`
	TeamName      string             `json:"team_name"`
	OwnerUsername string             `json:"owner_username"`
	Progress      int                `json:"progress"`
	KeyResults    []CommittedTeamKR  `json:"key_results"`
}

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
