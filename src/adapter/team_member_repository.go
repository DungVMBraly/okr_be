package adapter

import (
	"context"

	"github.com/BralyVN/optima-enduser-backend-adapter/models"
	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TeamMemberRepository struct {
	db *gorm.DB
}

func NewTeamMemberRepository(db *gorm.DB) *TeamMemberRepository {
	return &TeamMemberRepository{db: db}
}

func (r *TeamMemberRepository) Add(ctx context.Context, member *entities.TeamMember) error {
	m := toTeamMemberModel(member)
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}
	member.ID = m.ID
	member.CreatedAt = m.CreatedAt
	member.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *TeamMemberRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.TeamMember, error) {
	var m models.TeamMember
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return toTeamMemberEntity(&m), nil
}

func (r *TeamMemberRepository) FindAllByTeam(ctx context.Context, teamID uuid.UUID, page, pageSize int) ([]*entities.TeamMember, int64, error) {
	var total int64
	if err := r.db.WithContext(ctx).Model(&models.TeamMember{}).Where("team_id = ?", teamID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var ms []models.TeamMember
	offset := (page - 1) * pageSize
	if err := r.db.WithContext(ctx).Model(&models.TeamMember{}).
		Where("team_id = ?", teamID).
		Offset(offset).Limit(pageSize).Order("created_at asc").Find(&ms).Error; err != nil {
		return nil, 0, err
	}

	result := make([]*entities.TeamMember, len(ms))
	for i := range ms {
		result[i] = toTeamMemberEntity(&ms[i])
	}
	return result, total, nil
}

func (r *TeamMemberRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Delete(&models.TeamMember{}, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *TeamMemberRepository) FindAllByUsername(ctx context.Context, username string) ([]*entities.TeamMemberWithTeam, error) {
	type row struct {
		TeamID   string
		TeamName string
		Role     string
	}
	var rows []row
	err := r.db.WithContext(ctx).
		Table("team_members tm").
		Select("CAST(tm.team_id AS TEXT) AS team_id, t.name AS team_name, tm.role").
		Joins("JOIN teams t ON t.id = tm.team_id AND t.deleted_at IS NULL").
		Where("tm.username = ? AND tm.deleted_at IS NULL", username).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	result := make([]*entities.TeamMemberWithTeam, 0, len(rows))
	for _, r := range rows {
		result = append(result, &entities.TeamMemberWithTeam{
			TeamID:   r.TeamID,
			TeamName: r.TeamName,
			Role:     r.Role,
		})
	}
	return result, nil
}

func (r *TeamMemberRepository) ExistsByTeamAndUsername(ctx context.Context, teamID uuid.UUID, username string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.TeamMember{}).
		Where("team_id = ? AND username = ?", teamID, username).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func toTeamMemberModel(e *entities.TeamMember) models.TeamMember {
	return models.TeamMember{
		BaseModel: models.BaseModel{
			ID:        e.ID,
			CreatedBy: e.CreatedBy,
			UpdatedBy: e.UpdatedBy,
		},
		TeamID:      e.TeamID,
		Username:    e.Username,
		DisplayName: e.DisplayName,
		Role:        e.Role,
	}
}

func toTeamMemberEntity(m *models.TeamMember) *entities.TeamMember {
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
