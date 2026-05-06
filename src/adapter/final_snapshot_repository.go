package adapter

import (
	"context"

	"github.com/BralyVN/optima-enduser-backend-adapter/models"
	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/BralyVN/optima-enduser-backend-core/port"
	coreutils "github.com/BralyVN/optima-enduser-backend-core/share/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type FinalSnapshotRepository struct {
	db *gorm.DB
}

func NewFinalSnapshotRepository(db *gorm.DB) *FinalSnapshotRepository {
	return &FinalSnapshotRepository{db: db}
}

func (r *FinalSnapshotRepository) SupersedeActiveByCycle(ctx context.Context, cycleID uuid.UUID, updatedBy string) error {
	return r.db.WithContext(ctx).Model(&models.FinalSnapshot{}).
		Where("cycle_id = ? AND status = 'active'", cycleID).
		Updates(map[string]interface{}{
			"status":     "superseded",
			"updated_by": updatedBy,
		}).Error
}

func (r *FinalSnapshotRepository) CreateFullSnapshot(
	ctx context.Context,
	cycleID uuid.UUID,
	actor string,
	objectives []*entities.Objective,
	krs map[uuid.UUID][]*entities.KeyResult,
	progressMap map[uuid.UUID]int,
	checkinCountMap map[uuid.UUID]int64,
	weeklyProgressMap map[uuid.UUID][]port.WeeklyProgress,
) (*uuid.UUID, error) {
	var snapshotID uuid.UUID

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Supersede existing active snapshots
		if err := tx.Model(&models.FinalSnapshot{}).
			Where("cycle_id = ? AND status = 'active'", cycleID).
			Updates(map[string]interface{}{
				"status":     "superseded",
				"updated_by": actor,
			}).Error; err != nil {
			return err
		}

		// 2. Create new snapshot
		snap := &models.FinalSnapshot{
			CycleID: cycleID,
			Status:  entities.SnapshotStatusActive,
		}
		snap.CreatedBy = actor
		snap.UpdatedBy = actor
		if err := tx.Create(snap).Error; err != nil {
			return err
		}
		snapshotID = snap.ID

		// 3. Process each objective
		for _, obj := range objectives {
			objKRs := krs[obj.ID]

			// Compute final score = avg of KR progresses
			var totalProgress float64
			krCount := len(objKRs)
			for _, kr := range objKRs {
				p := progressMap[kr.ID]
				totalProgress += float64(p)
			}
			var finalScore float64
			if krCount > 0 {
				finalScore = totalProgress / float64(krCount)
			}

			cancelled := obj.Status == entities.ObjectiveStatusCancelled
			finalStatus := coreutils.FinalStatusFromScore(finalScore, cancelled)

			snapObj := &models.SnapshotObjective{
				SnapshotID:    snapshotID,
				ObjectiveID:   obj.ID,
				Title:         obj.Title,
				ObjectiveType: obj.ObjectiveType,
				TeamID:        obj.TeamID,
				FinalScore:    finalScore,
				FinalStatus:   finalStatus,
			}
			if err := tx.Create(snapObj).Error; err != nil {
				return err
			}

			// 4. Process each KR
			for _, kr := range objKRs {
				finalProgress := progressMap[kr.ID]
				checkinCount := checkinCountMap[kr.ID]
				noCheckin := checkinCount == 0
				noProgress := finalProgress == 0 && !noCheckin

				krCancelled := kr.Status == entities.KeyResultStatusCancelled
				krFinalStatus := coreutils.FinalStatusFromScore(float64(finalProgress), krCancelled)

				snapKR := &models.SnapshotKeyResult{
					SnapshotID:       snapshotID,
					ObjectiveID:      obj.ID,
					KRID:             kr.ID,
					Title:            kr.Title,
					FinalProgress:    finalProgress,
					FinalStatus:      krFinalStatus,
					NoProgressMarker: noProgress,
					NoCheckinMarker:  noCheckin,
				}
				if err := tx.Create(snapKR).Error; err != nil {
					return err
				}
			}

			// 5. Weekly progress for this objective
			weekly := weeklyProgressMap[obj.ID]
			for _, wp := range weekly {
				snapWP := &models.SnapshotWeeklyProgress{
					SnapshotID:  snapshotID,
					ObjectiveID: obj.ID,
					WeekNumber:  wp.WeekNumber,
					Progress:    float64(wp.Progress),
				}
				if err := tx.Create(snapWP).Error; err != nil {
					return err
				}
			}
		}

		// 6. Update okr_cycles.snapshot_id
		if err := tx.Model(&models.OKRCycle{}).
			Where("id = ?", cycleID).
			Update("snapshot_id", snapshotID).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}
	return &snapshotID, nil
}

func (r *FinalSnapshotRepository) UpdateCycleSnapshotID(ctx context.Context, cycleID, snapshotID uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&models.OKRCycle{}).
		Where("id = ?", cycleID).
		Update("snapshot_id", snapshotID).Error
}

func (r *FinalSnapshotRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.FinalSnapshotDetail, error) {
	var snap models.FinalSnapshot
	if err := r.db.WithContext(ctx).First(&snap, "id = ?", id).Error; err != nil {
		return nil, err
	}

	var snapObjs []models.SnapshotObjective
	if err := r.db.WithContext(ctx).Where("snapshot_id = ?", id).Find(&snapObjs).Error; err != nil {
		return nil, err
	}

	// Collect objective IDs
	objIDs := make([]uuid.UUID, len(snapObjs))
	for i, o := range snapObjs {
		objIDs[i] = o.ID
	}

	// Fetch KRs for all objectives in this snapshot
	var snapKRs []models.SnapshotKeyResult
	if len(objIDs) > 0 {
		if err := r.db.WithContext(ctx).Where("snapshot_id = ?", id).Find(&snapKRs).Error; err != nil {
			return nil, err
		}
	}

	// Index KRs by snapshot objective ID
	krsBySnapObj := make(map[uuid.UUID][]entities.SnapshotKeyResultDetail)
	for _, kr := range snapKRs {
		krsBySnapObj[kr.ObjectiveID] = append(krsBySnapObj[kr.ObjectiveID], entities.SnapshotKeyResultDetail{
			ID:               kr.ID,
			KRID:             kr.KRID,
			Title:            kr.Title,
			FinalProgress:    kr.FinalProgress,
			FinalStatus:      kr.FinalStatus,
			NoProgressMarker: kr.NoProgressMarker,
			NoCheckinMarker:  kr.NoCheckinMarker,
		})
	}

	detail := &entities.FinalSnapshotDetail{
		ID:        snap.ID,
		CycleID:   snap.CycleID,
		Status:    snap.Status,
		CreatedAt: snap.CreatedAt,
		CreatedBy: snap.CreatedBy,
	}

	for _, so := range snapObjs {
		krsForObj := krsBySnapObj[so.ObjectiveID]
		if krsForObj == nil {
			krsForObj = []entities.SnapshotKeyResultDetail{}
		}
		detail.Objectives = append(detail.Objectives, entities.SnapshotObjectiveDetail{
			ID:            so.ID,
			ObjectiveID:   so.ObjectiveID,
			Title:         so.Title,
			ObjectiveType: so.ObjectiveType,
			TeamID:        so.TeamID,
			FinalScore:    so.FinalScore,
			FinalStatus:   so.FinalStatus,
			KeyResults:    krsForObj,
		})
	}
	if detail.Objectives == nil {
		detail.Objectives = []entities.SnapshotObjectiveDetail{}
	}

	return detail, nil
}
