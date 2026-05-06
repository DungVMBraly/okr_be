package models

import (
	"github.com/google/uuid"
)

type SnapshotObjective struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SnapshotID    uuid.UUID  `gorm:"type:uuid;not null;index"`
	ObjectiveID   uuid.UUID  `gorm:"type:uuid;not null;index"`
	Title         string     `gorm:"type:varchar(500);not null"`
	ObjectiveType string     `gorm:"type:varchar(10);not null"`
	TeamID        *uuid.UUID `gorm:"type:uuid"`
	FinalScore    float64    `gorm:"type:numeric(5,2);not null;default:0"`
	FinalStatus   string     `gorm:"type:varchar(30);not null"`
}

func (SnapshotObjective) TableName() string { return "snapshot_objectives" }
