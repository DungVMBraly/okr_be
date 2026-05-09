package entities

import (
	"time"

	"github.com/google/uuid"
)

const (
	KeyResultStatusActive    = "active"
	KeyResultStatusCancelled = "cancelled"
	KeyResultStatusCompleted = "completed"
)

type KeyResult struct {
	ID              uuid.UUID  `json:"id"`
	ObjectiveID     uuid.UUID  `json:"objective_id"`
	Title           string     `json:"title"`
	Description     string     `json:"description,omitempty"`
	OwnerUsername   string     `json:"owner_username"`
	TargetValue     *float64   `json:"target_value,omitempty"`
	Unit            string     `json:"unit,omitempty"`
	Status          string     `json:"status"`
	CurrentProgress   int      `json:"current_progress"`              // computed from checkins, not stored
	LatestActualValue *float64 `json:"latest_actual_value,omitempty"` // actual value from most recent checkin
	NoProgress        bool     `json:"no_progress"`                   // true when CurrentProgress == 0
	NoCheckin         bool     `json:"no_checkin"`                    // true when no checkin record exists
	Assignees          []string `json:"assignees,omitempty"`
	Baseline            float64  `json:"baseline"`
	Direction           string   `json:"direction"`
	LastWeekProgress    *int     `json:"last_week_progress,omitempty"`
	LastWeekActualValue *float64 `json:"last_week_actual_value,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	CreatedBy       string     `json:"created_by"`
	UpdatedAt       time.Time  `json:"-"`
	UpdatedBy       string     `json:"-"`
	DeletedAt       *time.Time `json:"-"`
}
