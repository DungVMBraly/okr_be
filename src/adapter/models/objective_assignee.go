package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ObjectiveAssignee struct {
	ID          uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ObjectiveID uuid.UUID      `gorm:"type:uuid;not null"`
	Username    string         `gorm:"type:varchar(255);not null"`
	CreatedAt   time.Time      `gorm:"autoCreateTime"`
	CreatedBy   string         `gorm:"type:varchar(255)"`
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

func (ObjectiveAssignee) TableName() string { return "objective_assignees" }
