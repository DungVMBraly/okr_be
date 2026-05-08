package models

import "github.com/google/uuid"

// KeyResult GORM model — NO current_progress column; computed from checkins at read time.
type KeyResult struct {
	BaseModel
	ObjectiveID   uuid.UUID `gorm:"type:uuid;not null"`
	Title         string    `gorm:"type:varchar(500);not null"`
	Description   string    `gorm:"type:text"`
	OwnerUsername string    `gorm:"type:varchar(255);not null"`
	TargetValue   *float64  `gorm:"type:numeric(20,4)"`
	Unit          string    `gorm:"type:varchar(50)"`
	Status        string    `gorm:"type:varchar(20);not null;default:active"`
}

func (KeyResult) TableName() string { return "key_results" }
