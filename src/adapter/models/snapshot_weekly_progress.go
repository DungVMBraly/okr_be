package models

import "github.com/google/uuid"

type SnapshotWeeklyProgress struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SnapshotID  uuid.UUID `gorm:"type:uuid;not null;index"`
	ObjectiveID uuid.UUID `gorm:"type:uuid;not null;index"`
	WeekNumber  int       `gorm:"type:smallint;not null"`
	Progress    float64   `gorm:"type:numeric(5,2);not null;default:0"`
}

func (SnapshotWeeklyProgress) TableName() string { return "snapshot_weekly_progress" }
