package entities

import (
	"time"

	"github.com/google/uuid"
)

const (
	FinalNoteEntityObjective  = "objective"
	FinalNoteEntityKeyResult  = "key_result"
)

type FinalNote struct {
	ID         uuid.UUID   `json:"id"`
	EntityType string      `json:"entity_type"`
	EntityID   uuid.UUID   `json:"entity_id"`
	ParentID   *uuid.UUID  `json:"parent_id,omitempty"`
	Content    string      `json:"content"`
	Author     string      `json:"author"`
	CreatedAt  time.Time   `json:"created_at"`
	Replies    []FinalNote `json:"replies,omitempty"`
}
