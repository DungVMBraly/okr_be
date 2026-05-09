package port

import (
	"context"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
)

type IObjectiveRepository interface {
	Create(ctx context.Context, obj *entities.Objective) error
	FindByID(ctx context.Context, id uuid.UUID) (*entities.Objective, error)
	FindByCycle(ctx context.Context, cycleID uuid.UUID, objType string, teamID *uuid.UUID) ([]*entities.Objective, error)
	FindOrphanTeamObjectives(ctx context.Context, cycleID uuid.UUID) ([]*entities.Objective, error)
	Update(ctx context.Context, obj *entities.Objective) error
	Delete(ctx context.Context, id uuid.UUID) error
	CalculateProgress(ctx context.Context, objectiveIDs []uuid.UUID) (map[uuid.UUID]float64, error)
	GetCascadeLinks(ctx context.Context, teamObjectiveIDs []uuid.UUID) (map[uuid.UUID][]entities.CompanyLinkSummary, error)
	GetAggregateCounts(ctx context.Context, objectiveIDs []uuid.UUID) (map[uuid.UUID]entities.ObjectiveAggCounts, error)
	CancelObjective(ctx context.Context, id uuid.UUID, actor, reason string) error
	GetCheckinCountBatch(ctx context.Context, objectiveIDs []uuid.UUID, cycleID uuid.UUID, weekNumber int) (map[uuid.UUID][2]int, error)
}
