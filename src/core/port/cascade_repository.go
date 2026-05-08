package port

import (
	"context"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
)

type ICascadeRepository interface {
	Create(ctx context.Context, link *entities.CascadeLink) error
	Delete(ctx context.Context, id uuid.UUID) error
	FindByTeamObjective(ctx context.Context, teamObjID uuid.UUID) ([]*entities.CascadeLink, error)
	FindByCompanyObjective(ctx context.Context, companyObjID uuid.UUID) ([]*entities.CascadeLink, error)
	CountByTeamObjective(ctx context.Context, teamObjID uuid.UUID) (int64, error)
	// ExistsByPair checks uniqueness of (team_objective_id, company_kr_id) pair.
	ExistsByPair(ctx context.Context, teamObjID, companyKRID uuid.UUID) (bool, error)
	FindTeamObjectivesWithoutLinks(ctx context.Context, cycleID uuid.UUID) ([]*entities.Objective, error)
	FindCommittedObjectivesByKRID(ctx context.Context, companyKRID uuid.UUID) ([]entities.CommittedTeamObjective, error)
}
