package models

import (
	"time"

	"github.com/google/uuid"
)

type FinalNote struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	EntityType string     `gorm:"type:varchar(20);not null;index:idx_final_notes_entity"`
	EntityID   uuid.UUID  `gorm:"type:uuid;not null;index:idx_final_notes_entity"`
	ParentID   *uuid.UUID `gorm:"type:uuid;index"`
	Content    string     `gorm:"type:text;not null"`
	Author     string     `gorm:"type:varchar(255);not null"`
	CreatedAt  time.Time  `gorm:"autoCreateTime"`
}

func (FinalNote) TableName() string { return "final_notes" }
