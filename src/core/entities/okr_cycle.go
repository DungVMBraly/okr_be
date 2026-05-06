package entities

import (
	"time"

	"github.com/google/uuid"
)

const (
	CycleStatusDraft     = "draft"
	CycleStatusActive    = "active"
	CycleStatusReviewing = "reviewing"
	CycleStatusClosed    = "closed"
	CycleStatusCancelled = "cancelled"
)

// EditableStatuses — only cycles in these statuses can be modified via PUT.
var EditableStatuses = map[string]bool{
	CycleStatusDraft: true,
}

// ValidTransitions defines allowed state machine moves.
var ValidTransitions = map[string][]string{
	CycleStatusDraft:     {CycleStatusActive, CycleStatusCancelled},
	CycleStatusActive:    {CycleStatusReviewing, CycleStatusCancelled},
	CycleStatusReviewing: {CycleStatusClosed, CycleStatusCancelled},
	CycleStatusClosed:    {CycleStatusActive}, // reopen — story 2-4
}

// IsValidTransition returns true if moving from current to next is permitted.
func IsValidTransition(current, next string) bool {
	allowed, ok := ValidTransitions[current]
	if !ok {
		return false
	}
	for _, a := range allowed {
		if a == next {
			return true
		}
	}
	return false
}

// CanSubmitCheckin returns true only when the cycle is active.
func (c *OKRCycle) CanSubmitCheckin() bool {
	return c.Status == CycleStatusActive
}

// CanEditOKR returns true when the cycle allows creating or updating OKR content.
func (c *OKRCycle) CanEditOKR() bool {
	return c.Status == CycleStatusDraft || c.Status == CycleStatusActive
}

// CanDeleteOKR returns true when OKR entities can be deleted.
func (c *OKRCycle) CanDeleteOKR() bool {
	return c.Status == CycleStatusDraft || c.Status == CycleStatusActive
}

type OKRCycle struct {
	ID         uuid.UUID  `json:"id"`
	Name       string     `json:"name"`
	Year       int        `json:"year"`
	Quarter    int        `json:"quarter"`
	StartDate  time.Time  `json:"start_date"`
	EndDate    time.Time  `json:"end_date"`
	Status     string     `json:"status"`
	SnapshotID *uuid.UUID `json:"snapshot_id,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	CreatedBy  string     `json:"created_by"`
	UpdatedAt  time.Time  `json:"-"`
	UpdatedBy  string     `json:"-"`
	DeletedAt  *time.Time `json:"-"`
}
