package models

import (
	"time"

	"github.com/google/uuid"
)

type Checkin struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	KrID           uuid.UUID `gorm:"type:uuid;not null;index:idx_checkins_kr_created,priority:1"`
	CycleID        uuid.UUID `gorm:"type:uuid;not null;index:idx_checkins_cycle_week,priority:1;index:idx_checkins_cycle_submitter,priority:1"`
	Submitter      string    `gorm:"type:varchar(255);not null;index:idx_checkins_cycle_submitter,priority:2"`
	WeekNumber     int16     `gorm:"type:smallint;not null;index:idx_checkins_cycle_week,priority:2"`
	ProgressBefore int16     `gorm:"type:smallint;not null;check:progress_before_range,progress_before BETWEEN 0 AND 100"`
	ProgressAfter  int16     `gorm:"type:smallint;not null;check:progress_after_range,progress_after BETWEEN 0 AND 100"`
	ActualValue    *float64  `gorm:"type:numeric(20,4)"`
	ActualUnit     string    `gorm:"type:varchar(50)"`
	Note           string    `gorm:"type:text"`
	CreatedAt      time.Time `gorm:"autoCreateTime;index:idx_checkins_kr_created,priority:2,sort:desc"`
	CreatedBy      string    `gorm:"type:varchar(255)"`
}

func (Checkin) TableName() string { return "checkins" }
