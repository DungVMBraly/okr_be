package adapter

import (
	"context"
	"errors"
	"time"

	"github.com/BralyVN/optima-enduser-backend-adapter/models"
	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/BralyVN/optima-enduser-backend-core/port"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CheckinRepository struct {
	db *gorm.DB
}

func NewCheckinRepository(db *gorm.DB) *CheckinRepository {
	return &CheckinRepository{db: db}
}

func (r *CheckinRepository) Create(ctx context.Context, checkin *entities.Checkin) error {
	m := &models.Checkin{
		KrID:           checkin.KrID,
		CycleID:        checkin.CycleID,
		Submitter:      checkin.Submitter,
		WeekNumber:     int16(checkin.WeekNumber),
		ProgressBefore: int16(checkin.ProgressBefore),
		ProgressAfter:  int16(checkin.ProgressAfter),
		ActualValue:    checkin.ActualValue,
		ActualUnit:     checkin.ActualUnit,
		Note:           checkin.Note,
		CreatedBy:      checkin.CreatedBy,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	checkin.ID = m.ID
	checkin.CreatedAt = m.CreatedAt
	return nil
}

func (r *CheckinRepository) FindByKR(ctx context.Context, krID uuid.UUID) ([]*entities.Checkin, error) {
	var ms []models.Checkin
	if err := r.db.WithContext(ctx).Where("kr_id = ?", krID).Order("created_at DESC").Find(&ms).Error; err != nil {
		return nil, err
	}
	result := make([]*entities.Checkin, len(ms))
	for i, m := range ms {
		result[i] = toCheckinEntity(&m)
	}
	return result, nil
}

func (r *CheckinRepository) GetLatestProgressByKR(ctx context.Context, krID uuid.UUID) (int, error) {
	var m models.Checkin
	err := r.db.WithContext(ctx).
		Where("kr_id = ?", krID).
		Order("created_at DESC").
		First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return int(m.ProgressAfter), nil
}

func (r *CheckinRepository) GetLatestProgressBatch(ctx context.Context, krIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	if len(krIDs) == 0 {
		return map[uuid.UUID]int{}, nil
	}
	type row struct {
		KrID          uuid.UUID
		ProgressAfter int16
	}
	var rows []row
	err := r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT ON (kr_id) kr_id, progress_after
		FROM checkins
		WHERE kr_id IN (?)
		ORDER BY kr_id, created_at DESC
	`, krIDs).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	result := make(map[uuid.UUID]int, len(rows))
	for _, row := range rows {
		result[row.KrID] = int(row.ProgressAfter)
	}
	return result, nil
}

func (r *CheckinRepository) GetWeeklyProgressByObjective(ctx context.Context, objectiveID, cycleID uuid.UUID) ([]port.WeeklyProgress, error) {
	type row struct {
		WeekNumber int
		Progress   int
	}
	var rows []row
	err := r.db.WithContext(ctx).Raw(`
		SELECT c.week_number,
		       ROUND(AVG(c.progress_after))::int AS progress
		FROM checkins c
		JOIN key_results kr ON kr.id = c.kr_id
		WHERE kr.objective_id = ?
		  AND c.cycle_id = ?
		GROUP BY c.week_number
		ORDER BY c.week_number
	`, objectiveID, cycleID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	result := make([]port.WeeklyProgress, len(rows))
	for i, row := range rows {
		result[i] = port.WeeklyProgress{WeekNumber: row.WeekNumber, Progress: row.Progress}
	}
	return result, nil
}

func (r *CheckinRepository) CountByCycleAndKR(ctx context.Context, cycleID, krID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.Checkin{}).
		Where("cycle_id = ? AND kr_id = ?", cycleID, krID).
		Count(&count).Error
	return count, err
}

func (r *CheckinRepository) GetLastCheckinAtBatch(ctx context.Context, krIDs []uuid.UUID) (map[uuid.UUID]*time.Time, error) {
	if len(krIDs) == 0 {
		return map[uuid.UUID]*time.Time{}, nil
	}
	type row struct {
		KrID      uuid.UUID
		CreatedAt time.Time
	}
	var rows []row
	err := r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT ON (kr_id) kr_id, created_at
		FROM checkins
		WHERE kr_id IN (?)
		ORDER BY kr_id, created_at DESC
	`, krIDs).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	result := make(map[uuid.UUID]*time.Time, len(rows))
	for _, row := range rows {
		t := row.CreatedAt
		result[row.KrID] = &t
	}
	return result, nil
}

func (r *CheckinRepository) HasCheckedInThisWeekBatch(ctx context.Context, krIDs []uuid.UUID, cycleID uuid.UUID, weekNumber int) (map[uuid.UUID]bool, error) {
	if len(krIDs) == 0 {
		return map[uuid.UUID]bool{}, nil
	}
	var ids []uuid.UUID
	err := r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT kr_id FROM checkins
		WHERE kr_id IN (?) AND cycle_id = ? AND week_number = ?
	`, krIDs, cycleID, weekNumber).Scan(&ids).Error
	if err != nil {
		return nil, err
	}
	result := make(map[uuid.UUID]bool, len(krIDs))
	for _, id := range ids {
		result[id] = true
	}
	return result, nil
}

func (r *CheckinRepository) GetCheckedInKRIDsThisWeek(ctx context.Context, cycleID uuid.UUID, submitter string, weekNumber int) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT kr_id FROM checkins
		WHERE cycle_id = ? AND submitter = ? AND week_number = ?
	`, cycleID, submitter, weekNumber).Scan(&ids).Error
	if err != nil {
		return nil, err
	}
	return ids, nil
}

func (r *CheckinRepository) GetTeamCheckinDone(ctx context.Context, teamID uuid.UUID, cycleID uuid.UUID, weekNumber int) (int, error) {
	var count int
	err := r.db.WithContext(ctx).Raw(`
		SELECT COUNT(DISTINCT c.submitter)
		FROM checkins c
		JOIN key_results kr ON kr.id = c.kr_id AND kr.deleted_at IS NULL AND kr.status = 'active'
		JOIN objectives o ON o.id = kr.objective_id AND o.deleted_at IS NULL
		WHERE o.team_id = ?
		  AND o.cycle_id = ?
		  AND c.cycle_id = ?
		  AND c.week_number = ?
	`, teamID, cycleID, cycleID, weekNumber).Scan(&count).Error
	if err != nil {
		return 0, err
	}
	return count, nil
}

func toCheckinEntity(m *models.Checkin) *entities.Checkin {
	return &entities.Checkin{
		ID:             m.ID,
		KrID:           m.KrID,
		CycleID:        m.CycleID,
		Submitter:      m.Submitter,
		WeekNumber:     int(m.WeekNumber),
		ProgressBefore: int(m.ProgressBefore),
		ProgressAfter:  int(m.ProgressAfter),
		ActualValue:    m.ActualValue,
		ActualUnit:     m.ActualUnit,
		Note:           m.Note,
		CreatedAt:      m.CreatedAt,
		CreatedBy:      m.CreatedBy,
	}
}
