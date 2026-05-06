package adapter

import (
	"context"
	"errors"
	"time"

	"github.com/BralyVN/optima-enduser-backend-adapter/models"
	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TeamRepository struct {
	db *gorm.DB
}

func NewTeamRepository(db *gorm.DB) *TeamRepository {
	return &TeamRepository{db: db}
}

func (r *TeamRepository) Create(ctx context.Context, team *entities.Team) error {
	m := toTeamModel(team)
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}
	team.ID = m.ID
	team.CreatedAt = m.CreatedAt
	team.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *TeamRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.Team, error) {
	var m models.Team
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return toTeamEntity(&m), nil
}

func (r *TeamRepository) FindAll(ctx context.Context, page, pageSize int) ([]*entities.Team, int64, error) {
	// P7: use separate query objects for Count and Find to avoid GORM statement state bleed
	var total int64
	if err := r.db.WithContext(ctx).Model(&models.Team{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var ms []models.Team
	offset := (page - 1) * pageSize
	if err := r.db.WithContext(ctx).Model(&models.Team{}).
		Offset(offset).Limit(pageSize).Order("created_at desc").Find(&ms).Error; err != nil {
		return nil, 0, err
	}

	result := make([]*entities.Team, len(ms))
	for i := range ms {
		result[i] = toTeamEntity(&ms[i])
	}
	return result, total, nil
}

func (r *TeamRepository) Update(ctx context.Context, team *entities.Team) error {
	updates := map[string]interface{}{
		"name":       team.Name,
		"updated_by": team.UpdatedBy,
		"updated_at": time.Now(),
	}
	if team.Description != nil {
		updates["description"] = team.Description
	}

	// P6: check RowsAffected to detect TOCTOU deletion between FindByID and Update
	result := r.db.WithContext(ctx).Model(&models.Team{}).
		Where("id = ?", team.ID).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *TeamRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Team{}, "id = ?", id).Error
}

func (r *TeamRepository) ExistsByName(ctx context.Context, name string, excludeID *uuid.UUID) (bool, error) {
	// D3: case-insensitive match via ILIKE (PostgreSQL)
	q := r.db.WithContext(ctx).Model(&models.Team{}).Where("name ILIKE ?", name)
	if excludeID != nil {
		q = q.Where("id != ?", *excludeID)
	}
	var count int64
	if err := q.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *TeamRepository) GetTeamRole(ctx context.Context, teamID uuid.UUID, username string) (string, error) {
	var member models.TeamMember
	err := r.db.WithContext(ctx).
		Where("team_id = ? AND username = ? AND deleted_at IS NULL", teamID, username).
		First(&member).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return member.Role, nil
}

func (r *TeamRepository) FindMembershipsByUsername(ctx context.Context, username string) ([]*entities.TeamMember, error) {
	var ms []models.TeamMember
	if err := r.db.WithContext(ctx).
		Where("username = ? AND deleted_at IS NULL", username).
		Find(&ms).Error; err != nil {
		return nil, err
	}
	result := make([]*entities.TeamMember, len(ms))
	for i := range ms {
		result[i] = toTeamMemberEntityFromTeamRepo(&ms[i])
	}
	return result, nil
}

func toTeamMemberEntityFromTeamRepo(m *models.TeamMember) *entities.TeamMember {
	e := &entities.TeamMember{
		ID:          m.ID,
		TeamID:      m.TeamID,
		Username:    m.Username,
		DisplayName: m.DisplayName,
		Role:        m.Role,
		CreatedAt:   m.CreatedAt,
		CreatedBy:   m.CreatedBy,
		UpdatedAt:   m.UpdatedAt,
		UpdatedBy:   m.UpdatedBy,
	}
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		e.DeletedAt = &t
	}
	return e
}

func toTeamModel(e *entities.Team) models.Team {
	return models.Team{
		BaseModel: models.BaseModel{
			ID:        e.ID,
			CreatedBy: e.CreatedBy,
			UpdatedBy: e.UpdatedBy,
		},
		Name:        e.Name,
		Description: e.Description,
	}
}

func toTeamEntity(m *models.Team) *entities.Team {
	e := &entities.Team{
		ID:          m.ID,
		Name:        m.Name,
		Description: m.Description,
		CreatedAt:   m.CreatedAt,
		CreatedBy:   m.CreatedBy,
		UpdatedAt:   m.UpdatedAt,
		UpdatedBy:   m.UpdatedBy,
	}
	if m.DeletedAt.Valid {
		t := m.DeletedAt.Time
		e.DeletedAt = &t
	}
	return e
}
