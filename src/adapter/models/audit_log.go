package models

import (
	"time"

	"github.com/google/uuid"
)

// AuditLog does NOT embed BaseModel — it is immutable and append-only.
type AuditLog struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	EntityType string    `gorm:"type:varchar(50);not null;index:idx_audit_entity"`
	EntityID   uuid.UUID `gorm:"type:uuid;not null;index:idx_audit_entity"`
	Actor      string    `gorm:"type:varchar(255);not null"`
	Action     string    `gorm:"type:varchar(50);not null"`
	OldValue   string    `gorm:"type:text"`
	NewValue   string    `gorm:"type:text"`
	Reason     string    `gorm:"type:text"`
	CreatedAt  time.Time `gorm:"autoCreateTime;index:idx_audit_entity,sort:desc"`
	CreatedBy  string    `gorm:"type:varchar(255)"`
}

func (AuditLog) TableName() string { return "audit_logs" }
