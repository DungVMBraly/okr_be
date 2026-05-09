package port

import (
	"context"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
)

type LatestKRCheckin struct {
	Progress    int
	ActualValue *float64
}

type IKeyResultRepository interface {
	Create(ctx context.Context, kr *entities.KeyResult) error
	FindByID(ctx context.Context, id uuid.UUID) (*entities.KeyResult, error)
	FindByObjective(ctx context.Context, objectiveID uuid.UUID) ([]*entities.KeyResult, error)
	FindAssignedToUser(ctx context.Context, username string, cycleID uuid.UUID) ([]*entities.KeyResult, error)
	Update(ctx context.Context, kr *entities.KeyResult) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetLatestProgress(ctx context.Context, krID uuid.UUID) (int, error)
	GetLatestProgressBatch(ctx context.Context, krIDs []uuid.UUID) (map[uuid.UUID]int, error)
	GetLatestCheckinBatch(ctx context.Context, krIDs []uuid.UUID) (map[uuid.UUID]LatestKRCheckin, error)
	HasAnyCheckinBatch(ctx context.Context, krIDs []uuid.UUID) (map[uuid.UUID]bool, error)
	CancelKeyResult(ctx context.Context, id uuid.UUID, actor, reason string) error
	GetAssigneesBatch(ctx context.Context, krIDs []uuid.UUID) (map[uuid.UUID][]string, error)
	GetLastWeekCheckinBatch(ctx context.Context, krIDs []uuid.UUID, cycleID uuid.UUID, lastWeekNumber int) (map[uuid.UUID]LatestKRCheckin, error)
}
