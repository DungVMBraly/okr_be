package port

import (
	"context"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
)

type IFinalNoteRepository interface {
	Create(ctx context.Context, note *entities.FinalNote) error
	FindByEntity(ctx context.Context, entityType string, entityID uuid.UUID) ([]*entities.FinalNote, error)
	FindByID(ctx context.Context, id uuid.UUID) (*entities.FinalNote, error)
}
