package adapter

import (
	"context"
	"time"

	"github.com/BralyVN/optima-enduser-backend-adapter/models"
	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type KRAssigneeRepository struct {
	db *gorm.DB
}

func NewKRAssigneeRepository(db *gorm.DB) *KRAssigneeRepository {
	return &KRAssigneeRepository{db: db}
}

func (r *KRAssigneeRepository) Add(ctx context.Context, assignee *entities.KRAssignee) error {
	m := &models.KRAssignee{
		KrID:      assignee.KrID,
		Username:  assignee.Username,
		CreatedBy: assignee.CreatedBy,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	assignee.ID = m.ID
	assignee.CreatedAt = m.CreatedAt
	return nil
}

func (r *KRAssigneeRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.KRAssignee, error) {
	var m models.KRAssignee
	if err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&m).Error; err != nil {
		return nil, err
	}
	return toKRAssigneeEntity(&m), nil
}

func (r *KRAssigneeRepository) FindByKR(ctx context.Context, krID uuid.UUID) ([]*entities.KRAssignee, error) {
	var ms []models.KRAssignee
	if err := r.db.WithContext(ctx).Where("kr_id = ? AND deleted_at IS NULL", krID).Find(&ms).Error; err != nil {
		return nil, err
	}
	result := make([]*entities.KRAssignee, len(ms))
	for i := range ms {
		result[i] = toKRAssigneeEntity(&ms[i])
	}
	return result, nil
}

func (r *KRAssigneeRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&models.KRAssignee{}).
		Where("id = ?", id).
		Update("deleted_at", time.Now()).Error
}

func (r *KRAssigneeRepository) ExistsByKRAndUsername(ctx context.Context, krID uuid.UUID, username string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.KRAssignee{}).
		Where("kr_id = ? AND username = ? AND deleted_at IS NULL", krID, username).
		Count(&count).Error
	return count > 0, err
}

func (r *KRAssigneeRepository) IsAssigned(ctx context.Context, krID uuid.UUID, username string) (bool, error) {
	return r.ExistsByKRAndUsername(ctx, krID, username)
}

func toKRAssigneeEntity(m *models.KRAssignee) *entities.KRAssignee {
	return &entities.KRAssignee{
		ID:        m.ID,
		KrID:      m.KrID,
		Username:  m.Username,
		CreatedAt: m.CreatedAt,
		CreatedBy: m.CreatedBy,
	}
}
