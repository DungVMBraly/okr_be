package adapter

import (
	"context"

	"github.com/BralyVN/optima-enduser-backend-adapter/models"
	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/BralyVN/optima-enduser-backend-core/port"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type KeyResultRepository struct {
	db *gorm.DB
}

func NewKeyResultRepository(db *gorm.DB) *KeyResultRepository {
	return &KeyResultRepository{db: db}
}

func (r *KeyResultRepository) Create(ctx context.Context, kr *entities.KeyResult) error {
	direction := kr.Direction
	if direction == "" {
		direction = "increase"
	}
	m := &models.KeyResult{
		ObjectiveID:   kr.ObjectiveID,
		Title:         kr.Title,
		Description:   kr.Description,
		OwnerUsername: kr.OwnerUsername,
		TargetValue:   kr.TargetValue,
		Unit:          kr.Unit,
		Status:        entities.KeyResultStatusActive,
		Baseline:      kr.Baseline,
		Direction:     direction,
	}
	m.CreatedBy = kr.CreatedBy
	m.UpdatedBy = kr.CreatedBy
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	kr.ID = m.ID
	kr.CreatedAt = m.CreatedAt
	return nil
}

func (r *KeyResultRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.KeyResult, error) {
	var m models.KeyResult
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return toKeyResultEntity(&m), nil
}

func (r *KeyResultRepository) FindByObjective(ctx context.Context, objectiveID uuid.UUID) ([]*entities.KeyResult, error) {
	var ms []models.KeyResult
	if err := r.db.WithContext(ctx).Where("objective_id = ?", objectiveID).Find(&ms).Error; err != nil {
		return nil, err
	}
	result := make([]*entities.KeyResult, len(ms))
	for i := range ms {
		result[i] = toKeyResultEntity(&ms[i])
	}
	return result, nil
}

func (r *KeyResultRepository) Update(ctx context.Context, kr *entities.KeyResult) error {
	return r.db.WithContext(ctx).Model(&models.KeyResult{}).
		Where("id = ?", kr.ID).
		Updates(map[string]interface{}{
			"title":          kr.Title,
			"description":    kr.Description,
			"owner_username": kr.OwnerUsername,
			"target_value":   kr.TargetValue,
			"unit":           kr.Unit,
			"updated_by":     kr.UpdatedBy,
			"baseline":       kr.Baseline,
			"direction":      kr.Direction,
		}).Error
}

func (r *KeyResultRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&models.KeyResult{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *KeyResultRepository) FindAssignedToUser(ctx context.Context, username string, cycleID uuid.UUID) ([]*entities.KeyResult, error) {
	var ms []models.KeyResult
	err := r.db.WithContext(ctx).
		Joins("JOIN kr_assignees ON kr_assignees.kr_id = key_results.id AND kr_assignees.deleted_at IS NULL").
		Joins("JOIN objectives ON key_results.objective_id = objectives.id AND objectives.deleted_at IS NULL").
		Where("kr_assignees.username = ?", username).
		Where("objectives.cycle_id = ?", cycleID).
		Where("key_results.deleted_at IS NULL").
		Find(&ms).Error
	if err != nil {
		return nil, err
	}
	result := make([]*entities.KeyResult, len(ms))
	for i := range ms {
		result[i] = toKeyResultEntity(&ms[i])
	}
	return result, nil
}

func (r *KeyResultRepository) GetLatestProgress(ctx context.Context, krID uuid.UUID) (int, error) {
	var progress int
	err := r.db.WithContext(ctx).
		Table("checkins").
		Where("kr_id = ?", krID).
		Order("created_at DESC").
		Limit(1).
		Pluck("progress_after", &progress).Error
	if err != nil {
		return 0, nil
	}
	return progress, nil
}

func (r *KeyResultRepository) GetLatestProgressBatch(ctx context.Context, krIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	if len(krIDs) == 0 {
		return map[uuid.UUID]int{}, nil
	}
	type row struct {
		KrID     uuid.UUID
		Progress int
	}
	var rows []row
	err := r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT ON (kr_id) kr_id, progress_after AS progress
		FROM checkins
		WHERE kr_id IN (?)
		ORDER BY kr_id, created_at DESC
	`, krIDs).Scan(&rows).Error
	if err != nil {
		return map[uuid.UUID]int{}, nil
	}
	result := make(map[uuid.UUID]int, len(rows))
	for _, row := range rows {
		result[row.KrID] = row.Progress
	}
	return result, nil
}

func (r *KeyResultRepository) GetLatestCheckinBatch(ctx context.Context, krIDs []uuid.UUID) (map[uuid.UUID]port.LatestKRCheckin, error) {
	if len(krIDs) == 0 {
		return map[uuid.UUID]port.LatestKRCheckin{}, nil
	}
	type row struct {
		KrID        uuid.UUID
		Progress    int
		ActualValue *float64
	}
	var rows []row
	err := r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT ON (kr_id) kr_id, progress_after AS progress, actual_value
		FROM checkins
		WHERE kr_id IN (?)
		ORDER BY kr_id, created_at DESC
	`, krIDs).Scan(&rows).Error
	if err != nil {
		return map[uuid.UUID]port.LatestKRCheckin{}, nil
	}
	result := make(map[uuid.UUID]port.LatestKRCheckin, len(rows))
	for _, row := range rows {
		result[row.KrID] = port.LatestKRCheckin{
			Progress:    row.Progress,
			ActualValue: row.ActualValue,
		}
	}
	return result, nil
}

func (r *KeyResultRepository) HasAnyCheckinBatch(ctx context.Context, krIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
	if len(krIDs) == 0 {
		return map[uuid.UUID]bool{}, nil
	}
	type row struct {
		KrID uuid.UUID
	}
	var rows []row
	err := r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT kr_id FROM checkins WHERE kr_id IN (?)
	`, krIDs).Scan(&rows).Error
	if err != nil {
		return map[uuid.UUID]bool{}, nil
	}
	result := make(map[uuid.UUID]bool, len(rows))
	for _, row := range rows {
		result[row.KrID] = true
	}
	return result, nil
}

func (r *KeyResultRepository) CancelKeyResult(ctx context.Context, id uuid.UUID, actor, reason string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.KeyResult{}).
			Where("id = ?", id).
			Updates(map[string]interface{}{
				"status":     entities.KeyResultStatusCancelled,
				"updated_by": actor,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return tx.Exec(
			"INSERT INTO audit_logs (id, entity_type, entity_id, actor, action, reason, created_at, created_by) VALUES (gen_random_uuid(), ?, ?, ?, 'cancelled', ?, NOW(), ?)",
			"key_result", id, actor, reason, actor,
		).Error
	})
}

func toKeyResultEntity(m *models.KeyResult) *entities.KeyResult {
	e := &entities.KeyResult{
		ID:            m.ID,
		ObjectiveID:   m.ObjectiveID,
		Title:         m.Title,
		Description:   m.Description,
		OwnerUsername: m.OwnerUsername,
		TargetValue:   m.TargetValue,
		Unit:          m.Unit,
		Status:        m.Status,
		Baseline:      m.Baseline,
		Direction:     m.Direction,
		CreatedAt:     m.CreatedAt,
		CreatedBy:     m.CreatedBy,
		UpdatedAt:     m.UpdatedAt,
		UpdatedBy:     m.UpdatedBy,
	}
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		e.DeletedAt = &t
	}
	return e
}

func (r *KeyResultRepository) GetAssigneesBatch(ctx context.Context, krIDs []uuid.UUID) (map[uuid.UUID][]string, error) {
	if len(krIDs) == 0 {
		return map[uuid.UUID][]string{}, nil
	}
	type row struct {
		KrID     uuid.UUID
		Username string
	}
	var rows []row
	err := r.db.WithContext(ctx).Raw(`
		SELECT kr_id, username FROM kr_assignees
		WHERE kr_id IN (?) AND deleted_at IS NULL
		ORDER BY kr_id, created_at
	`, krIDs).Scan(&rows).Error
	if err != nil {
		return map[uuid.UUID][]string{}, nil
	}
	result := make(map[uuid.UUID][]string)
	for _, row := range rows {
		result[row.KrID] = append(result[row.KrID], row.Username)
	}
	return result, nil
}

func (r *KeyResultRepository) GetLastWeekCheckinBatch(ctx context.Context, krIDs []uuid.UUID, cycleID uuid.UUID, lastWeekNumber int) (map[uuid.UUID]port.LatestKRCheckin, error) {
	if len(krIDs) == 0 {
		return map[uuid.UUID]port.LatestKRCheckin{}, nil
	}
	type row struct {
		KrID        uuid.UUID
		Progress    int
		ActualValue *float64
	}
	var rows []row
	err := r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT ON (kr_id) kr_id, progress_after AS progress, actual_value
		FROM checkins
		WHERE kr_id = ANY(?) AND cycle_id = ? AND week_number = ?
		ORDER BY kr_id, created_at DESC
	`, krIDs, cycleID, lastWeekNumber).Scan(&rows).Error
	if err != nil {
		return map[uuid.UUID]port.LatestKRCheckin{}, nil
	}
	result := make(map[uuid.UUID]port.LatestKRCheckin, len(rows))
	for _, row := range rows {
		result[row.KrID] = port.LatestKRCheckin{
			Progress:    row.Progress,
			ActualValue: row.ActualValue,
		}
	}
	return result, nil
}
