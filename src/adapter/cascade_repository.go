package adapter

import (
	"context"
	"time"

	"github.com/BralyVN/optima-enduser-backend-adapter/models"
	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/BralyVN/optima-enduser-backend-core/port"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CascadeRepository struct {
	db           *gorm.DB
	objectiveRepo port.IObjectiveRepository
}

func NewCascadeRepository(db *gorm.DB, objectiveRepo port.IObjectiveRepository) *CascadeRepository {
	return &CascadeRepository{db: db, objectiveRepo: objectiveRepo}
}

func (r *CascadeRepository) Create(ctx context.Context, link *entities.CascadeLink) error {
	m := &models.ObjectiveCascadeLink{
		TeamObjectiveID:    link.TeamObjectiveID,
		CompanyObjectiveID: link.CompanyObjectiveID,
		CreatedBy:          link.CreatedBy,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	link.ID = m.ID
	link.CreatedAt = m.CreatedAt
	return nil
}

func (r *CascadeRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&models.ObjectiveCascadeLink{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *CascadeRepository) FindByTeamObjective(ctx context.Context, teamObjID uuid.UUID) ([]*entities.CascadeLink, error) {
	type linkRow struct {
		ID                 uuid.UUID `gorm:"column:id"`
		TeamObjectiveID    uuid.UUID `gorm:"column:team_objective_id"`
		CompanyObjectiveID uuid.UUID `gorm:"column:company_objective_id"`
		CompanyTitle       string    `gorm:"column:company_title"`
		CreatedAt          time.Time `gorm:"column:created_at"`
		CreatedBy          string    `gorm:"column:created_by"`
	}
	var rows []linkRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT l.id, l.team_objective_id, l.company_objective_id,
		       o.title AS company_title, l.created_at, l.created_by
		FROM objective_cascade_links l
		JOIN objectives o ON o.id = l.company_objective_id AND o.deleted_at IS NULL
		WHERE l.team_objective_id = ?
	`, teamObjID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return []*entities.CascadeLink{}, nil
	}

	companyIDs := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		companyIDs[i] = row.CompanyObjectiveID
	}
	progressMap, _ := r.objectiveRepo.CalculateProgress(ctx, companyIDs)

	result := make([]*entities.CascadeLink, len(rows))
	for i, row := range rows {
		result[i] = &entities.CascadeLink{
			ID:                 row.ID,
			TeamObjectiveID:    row.TeamObjectiveID,
			CompanyObjectiveID: row.CompanyObjectiveID,
			CompanyTitle:       row.CompanyTitle,
			CompanyProgress:    progressMap[row.CompanyObjectiveID],
			CreatedAt:          row.CreatedAt,
			CreatedBy:          row.CreatedBy,
		}
	}
	return result, nil
}

func (r *CascadeRepository) FindByCompanyObjective(ctx context.Context, companyObjID uuid.UUID) ([]*entities.CascadeLink, error) {
	var ms []models.ObjectiveCascadeLink
	if err := r.db.WithContext(ctx).Where("company_objective_id = ?", companyObjID).Find(&ms).Error; err != nil {
		return nil, err
	}
	result := make([]*entities.CascadeLink, len(ms))
	for i, m := range ms {
		result[i] = &entities.CascadeLink{
			ID:                 m.ID,
			TeamObjectiveID:    m.TeamObjectiveID,
			CompanyObjectiveID: m.CompanyObjectiveID,
			CreatedAt:          m.CreatedAt,
			CreatedBy:          m.CreatedBy,
		}
	}
	return result, nil
}

func (r *CascadeRepository) CountByTeamObjective(ctx context.Context, teamObjID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.ObjectiveCascadeLink{}).
		Where("team_objective_id = ?", teamObjID).
		Count(&count).Error
	return count, err
}

func (r *CascadeRepository) ExistsByPair(ctx context.Context, teamObjID, companyObjID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.ObjectiveCascadeLink{}).
		Where("team_objective_id = ? AND company_objective_id = ?", teamObjID, companyObjID).
		Count(&count).Error
	return count > 0, err
}

func (r *CascadeRepository) FindTeamObjectivesWithoutLinks(ctx context.Context, cycleID uuid.UUID) ([]*entities.Objective, error) {
	var ms []models.Objective
	err := r.db.WithContext(ctx).Raw(`
		SELECT * FROM objectives
		WHERE cycle_id = ?
		  AND objective_type = 'team'
		  AND deleted_at IS NULL
		  AND id NOT IN (
			SELECT DISTINCT team_objective_id FROM objective_cascade_links
		  )
	`, cycleID).Scan(&ms).Error
	if err != nil {
		return nil, err
	}
	result := make([]*entities.Objective, len(ms))
	for i := range ms {
		result[i] = toObjectiveEntity(&ms[i])
	}
	return result, nil
}
