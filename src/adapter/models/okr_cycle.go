package models

import (
	"time"

	"github.com/google/uuid"
)

type OKRCycle struct {
	BaseModel
	Name       string     `gorm:"type:varchar(255);not null"`
	Year       int        `gorm:"type:smallint;not null;uniqueIndex:uq_cycle_year_quarter"`
	Quarter    int        `gorm:"type:smallint;not null;uniqueIndex:uq_cycle_year_quarter;check:chk_quarter,quarter >= 1 AND quarter <= 4"`
	StartDate  time.Time  `gorm:"type:date;not null"`
	EndDate    time.Time  `gorm:"type:date;not null"`
	Status     string     `gorm:"type:varchar(20);not null;default:draft"`
	SnapshotID *uuid.UUID `gorm:"type:uuid"`
}

func (OKRCycle) TableName() string { return "okr_cycles" }
