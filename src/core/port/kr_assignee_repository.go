package port

import (
	"context"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
)

type IKRAssigneeRepository interface {
	Add(ctx context.Context, assignee *entities.KRAssignee) error
	FindByID(ctx context.Context, id uuid.UUID) (*entities.KRAssignee, error)
	FindByKR(ctx context.Context, krID uuid.UUID) ([]*entities.KRAssignee, error)
	SoftDelete(ctx context.Context, id uuid.UUID) error
	ExistsByKRAndUsername(ctx context.Context, krID uuid.UUID, username string) (bool, error)
	IsAssigned(ctx context.Context, krID uuid.UUID, username string) (bool, error)
}
