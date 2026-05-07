package adapter

import (
	"context"
	"time"

	"github.com/BralyVN/optima-enduser-backend-adapter/models"
	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ObjectiveAssigneeRepository struct {
	db *gorm.DB
}

func NewObjectiveAssigneeRepository(db *gorm.DB) *ObjectiveAssigneeRepository {
	return &ObjectiveAssigneeRepository{db: db}
}

func (r *ObjectiveAssigneeRepository) Add(ctx context.Context, assignee *entities.ObjectiveAssignee) error {
	m := &models.ObjectiveAssignee{
		ObjectiveID: assignee.ObjectiveID,
		Username:    assignee.Username,
		CreatedBy:   assignee.CreatedBy,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	assignee.ID = m.ID
	assignee.CreatedAt = m.CreatedAt
	return nil
}

func (r *ObjectiveAssigneeRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.ObjectiveAssignee, error) {
	var m models.ObjectiveAssignee
	if err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", id).First(&m).Error; err != nil {
		return nil, err
	}
	return toObjectiveAssigneeEntity(&m), nil
}

func (r *ObjectiveAssigneeRepository) FindByObjective(ctx context.Context, objectiveID uuid.UUID) ([]*entities.ObjectiveAssignee, error) {
	var ms []models.ObjectiveAssignee
	if err := r.db.WithContext(ctx).Where("objective_id = ? AND deleted_at IS NULL", objectiveID).Find(&ms).Error; err != nil {
		return nil, err
	}
	result := make([]*entities.ObjectiveAssignee, len(ms))
	for i := range ms {
		result[i] = toObjectiveAssigneeEntity(&ms[i])
	}
	return result, nil
}

func (r *ObjectiveAssigneeRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&models.ObjectiveAssignee{}).
		Where("id = ?", id).
		Update("deleted_at", time.Now()).Error
}

func (r *ObjectiveAssigneeRepository) ExistsByObjectiveAndUsername(ctx context.Context, objectiveID uuid.UUID, username string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.ObjectiveAssignee{}).
		Where("objective_id = ? AND username = ? AND deleted_at IS NULL", objectiveID, username).
		Count(&count).Error
	return count > 0, err
}

func toObjectiveAssigneeEntity(m *models.ObjectiveAssignee) *entities.ObjectiveAssignee {
	return &entities.ObjectiveAssignee{
		ID:          m.ID,
		ObjectiveID: m.ObjectiveID,
		Username:    m.Username,
		CreatedAt:   m.CreatedAt,
		CreatedBy:   m.CreatedBy,
	}
}
