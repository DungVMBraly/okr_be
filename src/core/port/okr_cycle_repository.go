package port

import (
	"context"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
)

type IOKRCycleRepository interface {
	Create(ctx context.Context, cycle *entities.OKRCycle) error
	FindByID(ctx context.Context, id uuid.UUID) (*entities.OKRCycle, error)
	FindAll(ctx context.Context) ([]*entities.OKRCycle, error)
	FindByStatus(ctx context.Context, status string) ([]*entities.OKRCycle, error)
	FindActive(ctx context.Context) (*entities.OKRCycle, error)
	Update(ctx context.Context, cycle *entities.OKRCycle) error
	UpdateStatus(ctx context.Context, id uuid.UUID, newStatus, updatedBy string) error
	Delete(ctx context.Context, id uuid.UUID) error
	ExistsByYearQuarter(ctx context.Context, year, quarter int, excludeID *uuid.UUID) (bool, error)
	TransitionWithAudit(ctx context.Context, id uuid.UUID, newStatus, updatedBy, reason, oldStatus string) error
	ReopenWithSnapshotSupersede(ctx context.Context, cycleID uuid.UUID, reason, updatedBy string) error
	CancelWithCascade(ctx context.Context, cycleID uuid.UUID, updatedBy string) error
}
