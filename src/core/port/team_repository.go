package port

import (
	"context"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
)

type ITeamRepository interface {
	Create(ctx context.Context, team *entities.Team) error
	FindByID(ctx context.Context, id uuid.UUID) (*entities.Team, error)
	FindAll(ctx context.Context, page, pageSize int) ([]*entities.Team, int64, error)
	Update(ctx context.Context, team *entities.Team) error
	Delete(ctx context.Context, id uuid.UUID) error
	ExistsByName(ctx context.Context, name string, excludeID *uuid.UUID) (bool, error)
	GetTeamRole(ctx context.Context, teamID uuid.UUID, username string) (string, error)
	FindMembershipsByUsername(ctx context.Context, username string) ([]*entities.TeamMember, error)
}
