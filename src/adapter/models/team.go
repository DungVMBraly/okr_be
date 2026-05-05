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
	TeamID      uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:uq_team_member,where:deleted_at IS NULL"`
	Username    string    `gorm:"type:varchar(255);not null;uniqueIndex:uq_team_member,where:deleted_at IS NULL"`
	DisplayName string    `gorm:"type:varchar(255)"`
	Role        string    `gorm:"type:varchar(50);not null"`
}

func (TeamMember) TableName() string { return "team_members" }
