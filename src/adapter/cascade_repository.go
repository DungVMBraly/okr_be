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
		TeamObjectiveID: link.TeamObjectiveID,
		CompanyKRID:     link.CompanyKRID,
		CreatedBy:       link.CreatedBy,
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
		CompanyKRID        uuid.UUID `gorm:"column:company_kr_id"`
		CompanyKRTitle     string    `gorm:"column:company_kr_title"`
		CompanyObjectiveID uuid.UUID `gorm:"column:company_objective_id"`
		CompanyObjTitle    string    `gorm:"column:company_obj_title"`
		CreatedAt          time.Time `gorm:"column:created_at"`
		CreatedBy          string    `gorm:"column:created_by"`
	}
	var rows []linkRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT l.id,
		       l.team_objective_id,
		       l.company_kr_id,
		       kr.title           AS company_kr_title,
		       o.id               AS company_objective_id,
		       o.title            AS company_obj_title,
		       l.created_at,
		       l.created_by
		FROM objective_cascade_links l
		JOIN key_results kr ON kr.id = l.company_kr_id AND kr.deleted_at IS NULL
		JOIN objectives  o  ON o.id  = kr.objective_id AND o.deleted_at IS NULL
		WHERE l.team_objective_id = ?
	`, teamObjID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return []*entities.CascadeLink{}, nil
	}

	// Fetch KR progress (latest checkin per KR)
	krIDs := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		krIDs[i] = row.CompanyKRID
	}
	type krProg struct {
		KrID     uuid.UUID `gorm:"column:kr_id"`
		Progress float64   `gorm:"column:progress"`
	}
	var progRows []krProg
	r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT ON (kr_id) kr_id,
		       progress_after::float AS progress
		FROM checkins
		WHERE kr_id = ANY(?)
		ORDER BY kr_id, created_at DESC
	`, krIDs).Scan(&progRows)
	progressMap := make(map[uuid.UUID]float64)
	for _, p := range progRows {
		progressMap[p.KrID] = p.Progress
	}

	result := make([]*entities.CascadeLink, len(rows))
	for i, row := range rows {
		result[i] = &entities.CascadeLink{
			ID:                 row.ID,
			TeamObjectiveID:    row.TeamObjectiveID,
			CompanyKRID:        row.CompanyKRID,
			CompanyKRTitle:     row.CompanyKRTitle,
			CompanyObjectiveID: row.CompanyObjectiveID,
			CompanyObjTitle:    row.CompanyObjTitle,
			CompanyProgress:    progressMap[row.CompanyKRID],
			CreatedAt:          row.CreatedAt,
			CreatedBy:          row.CreatedBy,
		}
	}
	return result, nil
}

// FindByCompanyObjective returns all cascade links whose company KR belongs to the given company objective.
func (r *CascadeRepository) FindByCompanyObjective(ctx context.Context, companyObjID uuid.UUID) ([]*entities.CascadeLink, error) {
	type linkRow struct {
		ID              uuid.UUID `gorm:"column:id"`
		TeamObjectiveID uuid.UUID `gorm:"column:team_objective_id"`
		CompanyKRID     uuid.UUID `gorm:"column:company_kr_id"`
		CreatedAt       time.Time `gorm:"column:created_at"`
		CreatedBy       string    `gorm:"column:created_by"`
	}
	var rows []linkRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT l.id, l.team_objective_id, l.company_kr_id, l.created_at, l.created_by
		FROM objective_cascade_links l
		JOIN key_results kr ON kr.id = l.company_kr_id AND kr.deleted_at IS NULL
		WHERE kr.objective_id = ?
	`, companyObjID).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	result := make([]*entities.CascadeLink, len(rows))
	for i, row := range rows {
		result[i] = &entities.CascadeLink{
			ID:                 row.ID,
			TeamObjectiveID:    row.TeamObjectiveID,
			CompanyKRID:        row.CompanyKRID,
			CompanyObjectiveID: companyObjID,
			CreatedAt:          row.CreatedAt,
			CreatedBy:          row.CreatedBy,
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

func (r *CascadeRepository) ExistsByPair(ctx context.Context, teamObjID, companyKRID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.ObjectiveCascadeLink{}).
		Where("team_objective_id = ? AND company_kr_id = ?", teamObjID, companyKRID).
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

func (r *CascadeRepository) FindCommittedObjectivesByKRID(ctx context.Context, companyKRID uuid.UUID) ([]entities.CommittedTeamObjective, error) {
	type objRow struct {
		ID            uuid.UUID `gorm:"column:id"`
		Title         string    `gorm:"column:title"`
		TeamID        uuid.UUID `gorm:"column:team_id"`
		TeamName      string    `gorm:"column:team_name"`
		OwnerUsername string    `gorm:"column:owner_username"`
	}
	var objRows []objRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT o.id, o.title, o.team_id, t.name AS team_name, o.owner_username
		FROM objective_cascade_links cl
		JOIN objectives o ON o.id = cl.team_objective_id AND o.deleted_at IS NULL
		JOIN teams t ON t.id = o.team_id AND t.deleted_at IS NULL
		WHERE cl.company_kr_id = ?
		ORDER BY t.name, o.title
	`, companyKRID).Scan(&objRows).Error
	if err != nil {
		return nil, err
	}
	if len(objRows) == 0 {
		return []entities.CommittedTeamObjective{}, nil
	}

	// Batch-load KRs for all team objectives
	objIDs := make([]uuid.UUID, len(objRows))
	for i, row := range objRows {
		objIDs[i] = row.ID
	}
	type krRow struct {
		ID            uuid.UUID `gorm:"column:id"`
		ObjectiveID   uuid.UUID `gorm:"column:objective_id"`
		Title         string    `gorm:"column:title"`
		OwnerUsername string    `gorm:"column:owner_username"`
	}
	var krRows []krRow
	r.db.WithContext(ctx).Raw(`
		SELECT id, objective_id, title, owner_username
		FROM key_results
		WHERE objective_id = ANY(?) AND deleted_at IS NULL AND status != 'cancelled'
		ORDER BY created_at
	`, objIDs).Scan(&krRows)

	// Batch-load latest progress for all KRs
	krIDList := make([]uuid.UUID, len(krRows))
	for i, kr := range krRows {
		krIDList[i] = kr.ID
	}
	progressMap := make(map[uuid.UUID]int)
	if len(krIDList) > 0 {
		type progRow struct {
			KrID     uuid.UUID `gorm:"column:kr_id"`
			Progress int       `gorm:"column:progress"`
		}
		var progRows []progRow
		r.db.WithContext(ctx).Raw(`
			SELECT DISTINCT ON (kr_id) kr_id, progress_after AS progress
			FROM checkins
			WHERE kr_id = ANY(?)
			ORDER BY kr_id, created_at DESC
		`, krIDList).Scan(&progRows)
		for _, p := range progRows {
			progressMap[p.KrID] = p.Progress
		}
	}

	// Group KRs by objective
	krsByObj := make(map[uuid.UUID][]entities.CommittedTeamKR)
	for _, kr := range krRows {
		krsByObj[kr.ObjectiveID] = append(krsByObj[kr.ObjectiveID], entities.CommittedTeamKR{
			ID:              kr.ID,
			Title:           kr.Title,
			OwnerUsername:   kr.OwnerUsername,
			CurrentProgress: progressMap[kr.ID],
		})
	}

	result := make([]entities.CommittedTeamObjective, len(objRows))
	for i, row := range objRows {
		krs := krsByObj[row.ID]
		if krs == nil {
			krs = []entities.CommittedTeamKR{}
		}
		// Progress = average of KR progresses
		progress := 0
		if len(krs) > 0 {
			sum := 0
			for _, kr := range krs {
				sum += kr.CurrentProgress
			}
			progress = sum / len(krs)
		}
		result[i] = entities.CommittedTeamObjective{
			ID:            row.ID,
			Title:         row.Title,
			TeamID:        row.TeamID,
			TeamName:      row.TeamName,
			OwnerUsername: row.OwnerUsername,
			Progress:      progress,
			KeyResults:    krs,
		}
	}
	return result, nil
}
