package port

import (
	"context"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
)

type IObjectiveAssigneeRepository interface {
	Add(ctx context.Context, assignee *entities.ObjectiveAssignee) error
	FindByID(ctx context.Context, id uuid.UUID) (*entities.ObjectiveAssignee, error)
	FindByObjective(ctx context.Context, objectiveID uuid.UUID) ([]*entities.ObjectiveAssignee, error)
	SoftDelete(ctx context.Context, id uuid.UUID) error
	ExistsByObjectiveAndUsername(ctx context.Context, objectiveID uuid.UUID, username string) (bool, error)
}
