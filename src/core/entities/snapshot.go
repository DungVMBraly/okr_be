package entities

import (
	"time"

	"github.com/google/uuid"
)

const (
	SnapshotStatusActive     = "active"
	SnapshotStatusSuperseded = "superseded"
)

type FinalSnapshotDetail struct {
	ID         uuid.UUID                `json:"id"`
	CycleID    uuid.UUID                `json:"cycle_id"`
	Status     string                   `json:"status"`
	CreatedAt  time.Time                `json:"created_at"`
	CreatedBy  string                   `json:"created_by"`
	Objectives []SnapshotObjectiveDetail `json:"objectives"`
}

type SnapshotObjectiveDetail struct {
	ID            uuid.UUID                 `json:"id"`
	ObjectiveID   uuid.UUID                 `json:"objective_id"`
	Title         string                    `json:"title"`
	ObjectiveType string                    `json:"objective_type"`
	TeamID        *uuid.UUID                `json:"team_id,omitempty"`
	FinalScore    float64                   `json:"final_score"`
	FinalStatus   string                    `json:"final_status"`
	KeyResults    []SnapshotKeyResultDetail `json:"key_results"`
}

type SnapshotKeyResultDetail struct {
	ID               uuid.UUID `json:"id"`
	KRID             uuid.UUID `json:"kr_id"`
	Title            string    `json:"title"`
	FinalProgress    int       `json:"final_progress"`
	FinalStatus      string    `json:"final_status"`
	NoProgressMarker bool      `json:"no_progress_marker"`
	NoCheckinMarker  bool      `json:"no_checkin_marker"`
}
