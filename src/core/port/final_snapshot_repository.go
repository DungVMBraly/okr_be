package port

import (
	"context"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
)

// IFinalSnapshotRepository handles persistence of cycle final snapshots.
type IFinalSnapshotRepository interface {
	SupersedeActiveByCycle(ctx context.Context, cycleID uuid.UUID, updatedBy string) error
	CreateFullSnapshot(
		ctx context.Context,
		cycleID uuid.UUID,
		actor string,
		objectives []*entities.Objective,
		krs map[uuid.UUID][]*entities.KeyResult,
		progressMap map[uuid.UUID]int,
		checkinCountMap map[uuid.UUID]int64,
		weeklyProgressMap map[uuid.UUID][]WeeklyProgress,
	) (*uuid.UUID, error)
	UpdateCycleSnapshotID(ctx context.Context, cycleID, snapshotID uuid.UUID) error
	FindByID(ctx context.Context, id uuid.UUID) (*entities.FinalSnapshotDetail, error)
}
