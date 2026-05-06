package models

import (
	"time"

	"github.com/google/uuid"
)

// ObjectiveCascadeLink records alignment between a Team Objective and a Company Objective.
// Hard-deleted (no soft delete) when the Team Objective is removed.
type ObjectiveCascadeLink struct {
	ID                 uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TeamObjectiveID    uuid.UUID `gorm:"type:uuid;not null;index"`
	CompanyObjectiveID uuid.UUID `gorm:"type:uuid;not null;index"`
	CreatedAt          time.Time `gorm:"autoCreateTime"`
	CreatedBy          string    `gorm:"type:varchar(255)"`
}

func (ObjectiveCascadeLink) TableName() string { return "objective_cascade_links" }
