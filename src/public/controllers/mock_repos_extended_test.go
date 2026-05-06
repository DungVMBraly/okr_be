package controllers_test

import (
	"context"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// mockDashboardRepo implements port.IDashboardRepository
type mockDashboardRepo struct {
	getCascadeTreeFn      func(ctx context.Context, cycleID uuid.UUID) (interface{}, error)
	getCompanyDashboardFn func(ctx context.Context, cycleID uuid.UUID) (*entities.CompanyDashboard, error)
	getTeamDashboardFn    func(ctx context.Context, teamID, cycleID uuid.UUID) (*entities.TeamDashboard, error)
	getCheckinRateFn      func(ctx context.Context, cycleID uuid.UUID, weekNumber int) (*entities.CheckinRateReport, error)
}

func (m *mockDashboardRepo) GetCascadeTree(ctx context.Context, cycleID uuid.UUID) (interface{}, error) {
	if m.getCascadeTreeFn != nil {
		return m.getCascadeTreeFn(ctx, cycleID)
	}
	return []interface{}{}, nil
}
func (m *mockDashboardRepo) GetCompanyDashboard(ctx context.Context, cycleID uuid.UUID) (*entities.CompanyDashboard, error) {
	if m.getCompanyDashboardFn != nil {
		return m.getCompanyDashboardFn(ctx, cycleID)
	}
	return &entities.CompanyDashboard{}, nil
}
func (m *mockDashboardRepo) GetTeamDashboard(ctx context.Context, teamID, cycleID uuid.UUID) (*entities.TeamDashboard, error) {
	if m.getTeamDashboardFn != nil {
		return m.getTeamDashboardFn(ctx, teamID, cycleID)
	}
	return &entities.TeamDashboard{}, nil
}
func (m *mockDashboardRepo) GetCheckinRate(ctx context.Context, cycleID uuid.UUID, weekNumber int) (*entities.CheckinRateReport, error) {
	if m.getCheckinRateFn != nil {
		return m.getCheckinRateFn(ctx, cycleID, weekNumber)
	}
	return &entities.CheckinRateReport{}, nil
}

// mockFinalNoteRepo implements port.IFinalNoteRepository
type mockFinalNoteRepo struct {
	createFn        func(ctx context.Context, note *entities.FinalNote) error
	findByEntityFn  func(ctx context.Context, entityType string, entityID uuid.UUID) ([]*entities.FinalNote, error)
	findByIDFn      func(ctx context.Context, id uuid.UUID) (*entities.FinalNote, error)
}

func (m *mockFinalNoteRepo) Create(ctx context.Context, note *entities.FinalNote) error {
	if m.createFn != nil {
		return m.createFn(ctx, note)
	}
	note.ID = uuid.New()
	return nil
}
func (m *mockFinalNoteRepo) FindByEntity(ctx context.Context, entityType string, entityID uuid.UUID) ([]*entities.FinalNote, error) {
	if m.findByEntityFn != nil {
		return m.findByEntityFn(ctx, entityType, entityID)
	}
	return []*entities.FinalNote{}, nil
}
func (m *mockFinalNoteRepo) FindByID(ctx context.Context, id uuid.UUID) (*entities.FinalNote, error) {
	if m.findByIDFn != nil {
		return m.findByIDFn(ctx, id)
	}
	return nil, gorm.ErrRecordNotFound
}
