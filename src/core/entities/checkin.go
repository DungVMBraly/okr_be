package entities

import (
	"time"

	"github.com/google/uuid"
)

type Checkin struct {
	ID             uuid.UUID `json:"id"`
	KrID           uuid.UUID `json:"kr_id"`
	CycleID        uuid.UUID `json:"cycle_id"`
	Submitter      string    `json:"submitter"`
	WeekNumber     int       `json:"week_number"`
	ProgressBefore int       `json:"progress_before"`
	ProgressAfter  int       `json:"progress_after"`
	ActualValue    *float64  `json:"actual_value,omitempty"`
	ActualUnit     string    `json:"actual_unit,omitempty"`
	Note           string    `json:"note,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	CreatedBy      string    `json:"created_by"`
}
