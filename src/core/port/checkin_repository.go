package port

import (
	"context"
	"time"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
)

type WeeklyProgress struct {
	WeekNumber int
	Progress   int
}

type ICheckinRepository interface {
	Create(ctx context.Context, checkin *entities.Checkin) error
	FindByKR(ctx context.Context, krID uuid.UUID) ([]*entities.Checkin, error)
	GetLatestProgressByKR(ctx context.Context, krID uuid.UUID) (int, error)
	GetLatestProgressBatch(ctx context.Context, krIDs []uuid.UUID) (map[uuid.UUID]int, error)
	GetLastCheckinAtBatch(ctx context.Context, krIDs []uuid.UUID) (map[uuid.UUID]*time.Time, error)
	GetWeeklyProgressByObjective(ctx context.Context, objectiveID, cycleID uuid.UUID) ([]WeeklyProgress, error)
	CountByCycleAndKR(ctx context.Context, cycleID, krID uuid.UUID) (int64, error)
	HasCheckedInThisWeekBatch(ctx context.Context, krIDs []uuid.UUID, cycleID uuid.UUID, weekNumber int) (map[uuid.UUID]bool, error)
	GetCheckedInKRIDsThisWeek(ctx context.Context, cycleID uuid.UUID, submitter string, weekNumber int) ([]uuid.UUID, error)
	GetTeamCheckinDone(ctx context.Context, teamID uuid.UUID, cycleID uuid.UUID, weekNumber int) (int, error)
}
