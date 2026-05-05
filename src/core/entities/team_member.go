package entities

import (
	"time"

	"github.com/google/uuid"
)

type TeamMember struct {
	ID          uuid.UUID  `json:"id"`
	TeamID      uuid.UUID  `json:"team_id"`
	Username    string     `json:"username"`
	DisplayName string     `json:"display_name"`
	Role        string     `json:"role"`
	CreatedAt   time.Time  `json:"created_at"`
	CreatedBy   string     `json:"created_by"`
	UpdatedAt   time.Time  `json:"-"`
	UpdatedBy   string     `json:"-"`
	DeletedAt   *time.Time `json:"-"`
}

var ValidMemberRoles = map[string]bool{
	"team_lead": true,
	"employee":  true,
}
