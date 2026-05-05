package controllers_test

import (
	"context"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
)

// mockTeamRepo implements port.ITeamRepository with configurable function fields.
type mockTeamRepo struct {
	createFn       func(ctx context.Context, team *entities.Team) error
	findByIDFn     func(ctx context.Context, id uuid.UUID) (*entities.Team, error)
	findAllFn      func(ctx context.Context, page, pageSize int) ([]*entities.Team, int64, error)
	updateFn       func(ctx context.Context, team *entities.Team) error
	deleteFn       func(ctx context.Context, id uuid.UUID) error
	existsByNameFn func(ctx context.Context, name string, excludeID *uuid.UUID) (bool, error)
}

func (m *mockTeamRepo) Create(ctx context.Context, team *entities.Team) error {
	if m.createFn != nil {
		return m.createFn(ctx, team)
	}
	return nil
}

func (m *mockTeamRepo) FindByID(ctx context.Context, id uuid.UUID) (*entities.Team, error) {
	if m.findByIDFn != nil {
		return m.findByIDFn(ctx, id)
	}
	return nil, nil
}

func (m *mockTeamRepo) FindAll(ctx context.Context, page, pageSize int) ([]*entities.Team, int64, error) {
	if m.findAllFn != nil {
		return m.findAllFn(ctx, page, pageSize)
	}
	return nil, 0, nil
}

func (m *mockTeamRepo) Update(ctx context.Context, team *entities.Team) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, team)
	}
	return nil
}

func (m *mockTeamRepo) Delete(ctx context.Context, id uuid.UUID) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}

func (m *mockTeamRepo) ExistsByName(ctx context.Context, name string, excludeID *uuid.UUID) (bool, error) {
	if m.existsByNameFn != nil {
		return m.existsByNameFn(ctx, name, excludeID)
	}
	return false, nil
}

// mockMemberRepo implements port.ITeamMemberRepository with configurable function fields.
type mockMemberRepo struct {
	addFn                     func(ctx context.Context, member *entities.TeamMember) error
	findByIDFn                func(ctx context.Context, id uuid.UUID) (*entities.TeamMember, error)
	findAllByTeamFn           func(ctx context.Context, teamID uuid.UUID, page, pageSize int) ([]*entities.TeamMember, int64, error)
	softDeleteFn              func(ctx context.Context, id uuid.UUID) error
	existsByTeamAndUsernameFn func(ctx context.Context, teamID uuid.UUID, username string) (bool, error)
}

func (m *mockMemberRepo) Add(ctx context.Context, member *entities.TeamMember) error {
	if m.addFn != nil {
		return m.addFn(ctx, member)
	}
	return nil
}

func (m *mockMemberRepo) FindByID(ctx context.Context, id uuid.UUID) (*entities.TeamMember, error) {
	if m.findByIDFn != nil {
		return m.findByIDFn(ctx, id)
	}
	return nil, nil
}

func (m *mockMemberRepo) FindAllByTeam(ctx context.Context, teamID uuid.UUID, page, pageSize int) ([]*entities.TeamMember, int64, error) {
	if m.findAllByTeamFn != nil {
		return m.findAllByTeamFn(ctx, teamID, page, pageSize)
	}
	return nil, 0, nil
}

func (m *mockMemberRepo) SoftDelete(ctx context.Context, id uuid.UUID) error {
	if m.softDeleteFn != nil {
		return m.softDeleteFn(ctx, id)
	}
	return nil
}

func (m *mockMemberRepo) ExistsByTeamAndUsername(ctx context.Context, teamID uuid.UUID, username string) (bool, error) {
	if m.existsByTeamAndUsernameFn != nil {
		return m.existsByTeamAndUsernameFn(ctx, teamID, username)
	}
	return false, nil
}
