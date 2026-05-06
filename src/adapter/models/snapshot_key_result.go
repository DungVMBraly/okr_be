package models

import (
	"github.com/google/uuid"
)

type SnapshotKeyResult struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SnapshotID       uuid.UUID `gorm:"type:uuid;not null;index"`
	ObjectiveID      uuid.UUID `gorm:"type:uuid;not null;index"`
	KRID             uuid.UUID `gorm:"type:uuid;not null;column:kr_id"`
	Title            string    `gorm:"type:varchar(500);not null"`
	FinalProgress    int       `gorm:"type:smallint;not null;default:0"`
	FinalStatus      string    `gorm:"type:varchar(30);not null"`
	NoProgressMarker bool      `gorm:"not null;default:false"`
	NoCheckinMarker  bool      `gorm:"not null;default:false"`
}

func (SnapshotKeyResult) TableName() string { return "snapshot_key_results" }
