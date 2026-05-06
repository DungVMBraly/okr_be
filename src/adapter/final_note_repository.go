package adapter

import (
	"context"

	"github.com/BralyVN/optima-enduser-backend-adapter/models"
	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type FinalNoteRepository struct {
	db *gorm.DB
}

func NewFinalNoteRepository(db *gorm.DB) *FinalNoteRepository {
	return &FinalNoteRepository{db: db}
}

func (r *FinalNoteRepository) Create(ctx context.Context, note *entities.FinalNote) error {
	m := &models.FinalNote{
		EntityType: note.EntityType,
		EntityID:   note.EntityID,
		ParentID:   note.ParentID,
		Content:    note.Content,
		Author:     note.Author,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	note.ID = m.ID
	note.CreatedAt = m.CreatedAt
	return nil
}

func (r *FinalNoteRepository) FindByEntity(ctx context.Context, entityType string, entityID uuid.UUID) ([]*entities.FinalNote, error) {
	var ms []models.FinalNote
	if err := r.db.WithContext(ctx).
		Where("entity_type = ? AND entity_id = ?", entityType, entityID).
		Order("created_at ASC").
		Find(&ms).Error; err != nil {
		return nil, err
	}
	result := make([]*entities.FinalNote, len(ms))
	for i, m := range ms {
		result[i] = toFinalNoteEntity(&m)
	}
	return result, nil
}

func (r *FinalNoteRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.FinalNote, error) {
	var m models.FinalNote
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return toFinalNoteEntity(&m), nil
}

func toFinalNoteEntity(m *models.FinalNote) *entities.FinalNote {
	return &entities.FinalNote{
		ID:         m.ID,
		EntityType: m.EntityType,
		EntityID:   m.EntityID,
		ParentID:   m.ParentID,
		Content:    m.Content,
		Author:     m.Author,
		CreatedAt:  m.CreatedAt,
	}
}
