package models

import "github.com/google/uuid"

type Team struct {
	BaseModel
	// P1: partial unique index enforced at DB level (active records only)
	Name        string  `gorm:"type:varchar(255);not null;uniqueIndex:uq_teams_name,where:deleted_at IS NULL"`
	Description *string `gorm:"type:text"`
}

func (Team) TableName() string { return "teams" }

type TeamMember struct {
	BaseModel
	// P2: use uuid.UUID to match FK type of Team.ID
	// P8: composite unique index prevents duplicate memberships
	TeamID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:uq_team_member"`
	UserID string    `gorm:"type:varchar(255);not null;uniqueIndex:uq_team_member"`
	Role   string    `gorm:"type:varchar(50);not null;default:'member'"`
}

func (TeamMember) TableName() string { return "team_members" }
