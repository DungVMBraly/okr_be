package adapter

import (
	"context"

	"github.com/BralyVN/optima-enduser-backend-adapter/models"
	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ObjectiveRepository struct {
	db *gorm.DB
}

func NewObjectiveRepository(db *gorm.DB) *ObjectiveRepository {
	return &ObjectiveRepository{db: db}
}

func (r *ObjectiveRepository) Create(ctx context.Context, obj *entities.Objective) error {
	m := &models.Objective{
		CycleID:       obj.CycleID,
		TeamID:        obj.TeamID,
		ObjectiveType: obj.ObjectiveType,
		Title:         obj.Title,
		Description:   obj.Description,
		OwnerUsername: obj.OwnerUsername,
		Status:        entities.ObjectiveStatusActive,
	}
	m.CreatedBy = obj.CreatedBy
	m.UpdatedBy = obj.CreatedBy
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	obj.ID = m.ID
	obj.CreatedAt = m.CreatedAt
	return nil
}

func (r *ObjectiveRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.Objective, error) {
	var m models.Objective
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return toObjectiveEntity(&m), nil
}

func (r *ObjectiveRepository) FindByCycle(ctx context.Context, cycleID uuid.UUID, objType string, teamID *uuid.UUID) ([]*entities.Objective, error) {
	var ms []models.Objective
	q := r.db.WithContext(ctx).Where("cycle_id = ? AND deleted_at IS NULL", cycleID)
	if objType != "" {
		q = q.Where("objective_type = ?", objType)
	}
	if teamID != nil {
		q = q.Where("team_id = ?", teamID)
	}
	if err := q.Find(&ms).Error; err != nil {
		return nil, err
	}
	result := make([]*entities.Objective, len(ms))
	for i := range ms {
		result[i] = toObjectiveEntity(&ms[i])
	}
	return result, nil
}

func (r *ObjectiveRepository) Update(ctx context.Context, obj *entities.Objective) error {
	return r.db.WithContext(ctx).Model(&models.Objective{}).
		Where("id = ?", obj.ID).
		Updates(map[string]interface{}{
			"title":          obj.Title,
			"description":    obj.Description,
			"owner_username": obj.OwnerUsername,
			"updated_by":     obj.UpdatedBy,
		}).Error
}

func (r *ObjectiveRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Delete(&models.Objective{}, "id = ?", id)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		// hard-delete cascade links for team objectives
		return tx.Where("team_objective_id = ?", id).Delete(&models.ObjectiveCascadeLink{}).Error
	})
}

func (r *ObjectiveRepository) FindOrphanTeamObjectives(ctx context.Context, cycleID uuid.UUID) ([]*entities.Objective, error) {
	var ms []models.Objective
	err := r.db.WithContext(ctx).Raw(`
		SELECT o.*
		FROM objectives o
		WHERE o.cycle_id = ?
		  AND o.objective_type = 'team'
		  AND o.deleted_at IS NULL
		  AND NOT EXISTS (
		      SELECT 1
		      FROM objective_cascade_links l
		      WHERE l.team_objective_id = o.id
		  )
	`, cycleID).Scan(&ms).Error
	if err != nil {
		return nil, err
	}
	result := make([]*entities.Objective, len(ms))
	for i, m := range ms {
		result[i] = toObjectiveEntity(&m)
	}
	return result, nil
}

func (r *ObjectiveRepository) GetCascadeLinks(ctx context.Context, teamObjectiveIDs []uuid.UUID) (map[uuid.UUID][]entities.CompanyLinkSummary, error) {
	if len(teamObjectiveIDs) == 0 {
		return map[uuid.UUID][]entities.CompanyLinkSummary{}, nil
	}
	type row struct {
		TeamObjectiveID    uuid.UUID
		CompanyObjectiveID uuid.UUID
		CompanyTitle       string
	}
	var rows []row
	err := r.db.WithContext(ctx).Raw(`
		SELECT l.team_objective_id, l.company_objective_id, o.title AS company_title
		FROM objective_cascade_links l
		JOIN objectives o ON o.id = l.company_objective_id AND o.deleted_at IS NULL
		WHERE l.team_objective_id = ANY(?)
	`, teamObjectiveIDs).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	result := make(map[uuid.UUID][]entities.CompanyLinkSummary)
	for _, r := range rows {
		result[r.TeamObjectiveID] = append(result[r.TeamObjectiveID], entities.CompanyLinkSummary{
			ID:    r.CompanyObjectiveID,
			Title: r.CompanyTitle,
		})
	}
	return result, nil
}

func (r *ObjectiveRepository) CalculateProgress(ctx context.Context, objectiveIDs []uuid.UUID) (map[uuid.UUID]float64, error) {
	if len(objectiveIDs) == 0 {
		return map[uuid.UUID]float64{}, nil
	}
	type row struct {
		ObjectiveID uuid.UUID
		Progress    float64
	}
	var rows []row
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			kr.objective_id,
			COALESCE(AVG(COALESCE(latest.progress_after, 0)), 0) AS progress
		FROM key_results kr
		LEFT JOIN LATERAL (
			SELECT progress_after
			FROM checkins
			WHERE kr_id = kr.id
			ORDER BY created_at DESC
			LIMIT 1
		) latest ON true
		WHERE kr.objective_id = ANY(?)
		  AND kr.deleted_at IS NULL
		GROUP BY kr.objective_id
	`, objectiveIDs).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	result := make(map[uuid.UUID]float64, len(objectiveIDs))
	for _, id := range objectiveIDs {
		result[id] = 0
	}
	for _, row := range rows {
		result[row.ObjectiveID] = row.Progress
	}
	return result, nil
}

func (r *ObjectiveRepository) CancelObjective(ctx context.Context, id uuid.UUID, actor, reason string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&models.Objective{}).
			Where("id = ?", id).
			Updates(map[string]interface{}{
				"status":     entities.ObjectiveStatusCancelled,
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
			"objective", id, actor, reason, actor,
		).Error
	})
}

func toObjectiveEntity(m *models.Objective) *entities.Objective {
	e := &entities.Objective{
		ID:            m.ID,
		CycleID:       m.CycleID,
		TeamID:        m.TeamID,
		ObjectiveType: m.ObjectiveType,
		Title:         m.Title,
		Description:   m.Description,
		OwnerUsername: m.OwnerUsername,
		Status:        m.Status,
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
