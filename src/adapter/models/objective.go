package models

import "github.com/google/uuid"

type Objective struct {
	BaseModel
	CycleID       uuid.UUID  `gorm:"type:uuid;not null"`
	TeamID        *uuid.UUID `gorm:"type:uuid"`
	ObjectiveType string     `gorm:"type:varchar(10);not null"`
	Title         string     `gorm:"type:varchar(500);not null"`
	Description   string     `gorm:"type:text"`
	OwnerUsername string     `gorm:"type:varchar(255);not null"`
	Status        string     `gorm:"type:varchar(20);not null;default:active"`
}

func (Objective) TableName() string { return "objectives" }
