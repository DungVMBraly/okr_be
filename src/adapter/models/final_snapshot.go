package models

import "github.com/google/uuid"

type FinalSnapshot struct {
	BaseModel
	CycleID uuid.UUID `gorm:"type:uuid;not null;index"`
	Status  string    `gorm:"type:varchar(20);not null;default:active"`
}

func (FinalSnapshot) TableName() string { return "final_snapshots" }
