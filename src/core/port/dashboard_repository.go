package port

import (
	"context"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
)

type IDashboardRepository interface {
	GetCascadeTree(ctx context.Context, cycleID uuid.UUID) (interface{}, error)
	GetCompanyDashboard(ctx context.Context, cycleID uuid.UUID) (*entities.CompanyDashboard, error)
	GetTeamDashboard(ctx context.Context, teamID, cycleID uuid.UUID) (*entities.TeamDashboard, error)
	GetCheckinRate(ctx context.Context, cycleID uuid.UUID, weekNumber int) (*entities.CheckinRateReport, error)
}
