package entities

import (
	"time"

	"github.com/google/uuid"
)

const (
	ObjectiveTypeCompany   = "company"
	ObjectiveTypeTeam      = "team"
	ObjectiveStatusActive    = "active"
	ObjectiveStatusCancelled = "cancelled"
	ObjectiveStatusCompleted = "completed"
)

type CompanyLinkSummary struct {
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title"`
}

type ObjectiveAggCounts struct {
	KRCount      int
	TeamObjCount int
}

type Objective struct {
	ID            uuid.UUID             `json:"id"`
	CycleID       uuid.UUID             `json:"cycle_id"`
	TeamID        *uuid.UUID            `json:"team_id,omitempty"`
	ObjectiveType string                `json:"objective_type"`
	Title         string                `json:"title"`
	Description   string                `json:"description,omitempty"`
	OwnerUsername string                `json:"owner_username"`
	Status        string                `json:"status"`
	Progress      float64               `json:"progress"`
	CompanyLinks  []CompanyLinkSummary  `json:"company_links,omitempty"`
	KRCount       int                   `json:"kr_count"`
	TeamObjCount  int                   `json:"team_obj_count,omitempty"`
	CheckinDone   int                   `json:"checkin_done"`
	CheckinTotal  int                   `json:"checkin_total"`
	CreatedAt     time.Time             `json:"created_at"`
	CreatedBy     string                `json:"created_by"`
	UpdatedAt     time.Time             `json:"-"`
	UpdatedBy     string                `json:"-"`
	DeletedAt     *time.Time            `json:"-"`
}
