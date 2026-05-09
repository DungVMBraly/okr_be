package port

import (
	"context"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
)

type ITeamMemberRepository interface {
	Add(ctx context.Context, member *entities.TeamMember) error
	FindByID(ctx context.Context, id uuid.UUID) (*entities.TeamMember, error)
	FindAllByTeam(ctx context.Context, teamID uuid.UUID, page, pageSize int) ([]*entities.TeamMember, int64, error)
	FindAllByUsername(ctx context.Context, username string) ([]*entities.TeamMemberWithTeam, error)
	SoftDelete(ctx context.Context, id uuid.UUID) error
	CountByTeam(ctx context.Context, teamID uuid.UUID) (int64, error)
}
