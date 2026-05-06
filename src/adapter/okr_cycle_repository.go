package adapter

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/BralyVN/optima-enduser-backend-adapter/models"
	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OKRCycleRepository struct {
	db *gorm.DB
}

func NewOKRCycleRepository(db *gorm.DB) *OKRCycleRepository {
	return &OKRCycleRepository{db: db}
}

func (r *OKRCycleRepository) Create(ctx context.Context, cycle *entities.OKRCycle) error {
	m := toOKRCycleModel(cycle)
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}
	cycle.ID = m.ID
	cycle.CreatedAt = m.CreatedAt
	cycle.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *OKRCycleRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.OKRCycle, error) {
	var m models.OKRCycle
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return toOKRCycleEntity(&m), nil
}

func (r *OKRCycleRepository) FindAll(ctx context.Context) ([]*entities.OKRCycle, error) {
	var ms []models.OKRCycle
	if err := r.db.WithContext(ctx).Order("year DESC, quarter DESC").Find(&ms).Error; err != nil {
		return nil, err
	}
	result := make([]*entities.OKRCycle, len(ms))
	for i := range ms {
		result[i] = toOKRCycleEntity(&ms[i])
	}
	return result, nil
}

func (r *OKRCycleRepository) FindByStatus(ctx context.Context, status string) ([]*entities.OKRCycle, error) {
	var ms []models.OKRCycle
	if err := r.db.WithContext(ctx).Where("status = ?", status).Order("year DESC, quarter DESC").Find(&ms).Error; err != nil {
		return nil, err
	}
	result := make([]*entities.OKRCycle, len(ms))
	for i := range ms {
		result[i] = toOKRCycleEntity(&ms[i])
	}
	return result, nil
}

func (r *OKRCycleRepository) FindActive(ctx context.Context) (*entities.OKRCycle, error) {
	var m models.OKRCycle
	err := r.db.WithContext(ctx).Where("status = ?", "active").First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return toOKRCycleEntity(&m), nil
}

func (r *OKRCycleRepository) Update(ctx context.Context, cycle *entities.OKRCycle) error {
	m := toOKRCycleModel(cycle)
	return r.db.WithContext(ctx).Save(&m).Error
}

func (r *OKRCycleRepository) UpdateStatus(ctx context.Context, id uuid.UUID, newStatus, updatedBy string) error {
	result := r.db.WithContext(ctx).Model(&models.OKRCycle{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     newStatus,
			"updated_by": updatedBy,
			"updated_at": time.Now(),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *OKRCycleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&models.OKRCycle{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *OKRCycleRepository) ExistsByYearQuarter(ctx context.Context, year, quarter int, excludeID *uuid.UUID) (bool, error) {
	q := r.db.WithContext(ctx).Model(&models.OKRCycle{}).Where("year = ? AND quarter = ?", year, quarter)
	if excludeID != nil {
		q = q.Where("id <> ?", *excludeID)
	}
	var count int64
	err := q.Count(&count).Error
	return count > 0, err
}

func (r *OKRCycleRepository) TransitionWithAudit(
	ctx context.Context,
	id uuid.UUID,
	newStatus, updatedBy, reason, oldStatus string,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.OKRCycle{}).
			Where("id = ?", id).
			Updates(map[string]interface{}{
				"status":     newStatus,
				"updated_by": updatedBy,
				"updated_at": time.Now(),
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		oldJSON, _ := json.Marshal(map[string]string{"status": oldStatus})
		newJSON, _ := json.Marshal(map[string]string{"status": newStatus})
		log := models.AuditLog{
			EntityType: "okr_cycle",
			EntityID:   id,
			Actor:      updatedBy,
			Action:     "state_changed",
			OldValue:   string(oldJSON),
			NewValue:   string(newJSON),
			Reason:     reason,
			CreatedBy:  updatedBy,
		}
		return tx.Create(&log).Error
	})
}

func (r *OKRCycleRepository) CancelWithCascade(
	ctx context.Context,
	cycleID uuid.UUID,
	updatedBy string,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Read old status for audit log
		var oldStatus string
		tx.Model(&models.OKRCycle{}).Where("id = ?", cycleID).Pluck("status", &oldStatus)

		// 2. Cancel cycle
		result := tx.Model(&models.OKRCycle{}).
			Where("id = ?", cycleID).
			Updates(map[string]interface{}{
				"status":     "cancelled",
				"updated_by": updatedBy,
				"updated_at": time.Now(),
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		// 3. Cancel all objectives (raw SQL; no-op if table empty or does not exist yet)
		if err := tx.Exec(
			"UPDATE objectives SET status='cancelled', updated_by=? WHERE cycle_id=? AND deleted_at IS NULL",
			updatedBy, cycleID,
		).Error; err != nil {
			return err
		}

		// 4. Cancel all key results under those objectives
		if err := tx.Exec(
			`UPDATE key_results SET status='cancelled', updated_by=?
             WHERE objective_id IN (
                 SELECT id FROM objectives WHERE cycle_id=? AND deleted_at IS NULL
             ) AND deleted_at IS NULL`,
			updatedBy, cycleID,
		).Error; err != nil {
			return err
		}

		// 5. Audit log
		oldJSON, _ := json.Marshal(map[string]string{"status": oldStatus})
		newJSON, _ := json.Marshal(map[string]string{"status": "cancelled"})
		log := models.AuditLog{
			EntityType: "okr_cycle",
			EntityID:   cycleID,
			Actor:      updatedBy,
			Action:     "cancelled",
			OldValue:   string(oldJSON),
			NewValue:   string(newJSON),
			CreatedBy:  updatedBy,
		}
		return tx.Create(&log).Error
	})
}

func (r *OKRCycleRepository) ReopenWithSnapshotSupersede(
	ctx context.Context,
	cycleID uuid.UUID,
	reason, updatedBy string,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.OKRCycle{}).
			Where("id = ?", cycleID).
			Updates(map[string]interface{}{
				"status":     "active",
				"updated_by": updatedBy,
				"updated_at": time.Now(),
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		if err := tx.Model(&models.FinalSnapshot{}).
			Where("cycle_id = ? AND status = 'active'", cycleID).
			Updates(map[string]interface{}{
				"status":     "superseded",
				"updated_by": updatedBy,
			}).Error; err != nil {
			return err
		}

		oldJSON, _ := json.Marshal(map[string]string{"status": "closed"})
		newJSON, _ := json.Marshal(map[string]string{"status": "active"})
		log := models.AuditLog{
			EntityType: "okr_cycle",
			EntityID:   cycleID,
			Actor:      updatedBy,
			Action:     "reopened",
			OldValue:   string(oldJSON),
			NewValue:   string(newJSON),
			Reason:     reason,
			CreatedBy:  updatedBy,
		}
		return tx.Create(&log).Error
	})
}

func toOKRCycleModel(e *entities.OKRCycle) models.OKRCycle {
	m := models.OKRCycle{
		BaseModel: models.BaseModel{
			ID:        e.ID,
			CreatedBy: e.CreatedBy,
			UpdatedBy: e.UpdatedBy,
		},
		Name:       e.Name,
		Year:       e.Year,
		Quarter:    e.Quarter,
		StartDate:  e.StartDate,
		EndDate:    e.EndDate,
		Status:     e.Status,
		SnapshotID: e.SnapshotID,
	}
	return m
}

func toOKRCycleEntity(m *models.OKRCycle) *entities.OKRCycle {
	e := &entities.OKRCycle{
		ID:         m.ID,
		Name:       m.Name,
		Year:       m.Year,
		Quarter:    m.Quarter,
		StartDate:  m.StartDate,
		EndDate:    m.EndDate,
		Status:     m.Status,
		SnapshotID: m.SnapshotID,
		CreatedAt:  m.CreatedAt,
		CreatedBy:  m.CreatedBy,
		UpdatedAt:  m.UpdatedAt,
		UpdatedBy:  m.UpdatedBy,
	}
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		e.DeletedAt = &t
	}
	return e
}
