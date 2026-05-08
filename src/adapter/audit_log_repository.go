package adapter

import (
	"context"

	"github.com/BralyVN/optima-enduser-backend-adapter/models"
	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuditLogRepository struct {
	db *gorm.DB
}

func NewAuditLogRepository(db *gorm.DB) *AuditLogRepository {
	return &AuditLogRepository{db: db}
}

func (r *AuditLogRepository) Create(ctx context.Context, log *entities.AuditLog) error {
	m := models.AuditLog{
		EntityType: log.EntityType,
		EntityID:   log.EntityID,
		Actor:      log.Actor,
		Action:     log.Action,
		OldValue:   log.OldValue,
		NewValue:   log.NewValue,
		Reason:     log.Reason,
		CreatedBy:  log.CreatedBy,
	}
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}
	log.ID = m.ID
	log.CreatedAt = m.CreatedAt
	return nil
}

func (r *AuditLogRepository) FindByEntity(ctx context.Context, entityType string, entityID uuid.UUID) ([]*entities.AuditLog, error) {
	var ms []models.AuditLog
	err := r.db.WithContext(ctx).
		Where("entity_type = ? AND entity_id = ?", entityType, entityID).
		Order("created_at DESC").
		Find(&ms).Error
	if err != nil {
		return nil, err
	}
	return toAuditLogEntities(ms), nil
}

func (r *AuditLogRepository) FindByCycleID(ctx context.Context, cycleID uuid.UUID) ([]*entities.AuditLog, error) {
	var ms []models.AuditLog
	err := r.db.WithContext(ctx).
		Where(`
			(entity_type = 'okr_cycle' AND entity_id = ?)
			OR entity_id IN (SELECT id FROM objectives WHERE cycle_id = ?)
			OR entity_id IN (
				SELECT id FROM key_results
				WHERE objective_id IN (SELECT id FROM objectives WHERE cycle_id = ?)
				AND deleted_at IS NULL
			)
		`, cycleID, cycleID, cycleID).
		Order("created_at DESC").
		Find(&ms).Error
	if err != nil {
		return nil, err
	}
	return toAuditLogEntities(ms), nil
}

func toAuditLogEntities(ms []models.AuditLog) []*entities.AuditLog {
	result := make([]*entities.AuditLog, len(ms))
	for i, m := range ms {
		result[i] = &entities.AuditLog{
			ID:         m.ID,
			EntityType: m.EntityType,
			EntityID:   m.EntityID,
			Actor:      m.Actor,
			Action:     m.Action,
			OldValue:   m.OldValue,
			NewValue:   m.NewValue,
			Reason:     m.Reason,
			CreatedAt:  m.CreatedAt,
			CreatedBy:  m.CreatedBy,
		}
	}
	return result
}
