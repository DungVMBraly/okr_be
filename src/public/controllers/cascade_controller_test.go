package controllers_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/BralyVN/okrs-api/controllers"
	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type mockCascadeRepo struct {
	createFn                         func(ctx context.Context, link *entities.CascadeLink) error
	deleteFn                         func(ctx context.Context, id uuid.UUID) error
	findByTeamObjectiveFn            func(ctx context.Context, teamObjID uuid.UUID) ([]*entities.CascadeLink, error)
	findByCompanyObjectiveFn         func(ctx context.Context, companyObjID uuid.UUID) ([]*entities.CascadeLink, error)
	countByTeamObjectiveFn           func(ctx context.Context, teamObjID uuid.UUID) (int64, error)
	existsByPairFn                   func(ctx context.Context, teamObjID, companyObjID uuid.UUID) (bool, error)
	findTeamObjectivesWithoutLinksFn func(ctx context.Context, cycleID uuid.UUID) ([]*entities.Objective, error)
}

func (m *mockCascadeRepo) Create(ctx context.Context, link *entities.CascadeLink) error {
	if m.createFn != nil {
		return m.createFn(ctx, link)
	}
	link.ID = uuid.New()
	link.CreatedAt = time.Now()
	return nil
}
func (m *mockCascadeRepo) Delete(ctx context.Context, id uuid.UUID) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}
func (m *mockCascadeRepo) FindByTeamObjective(ctx context.Context, teamObjID uuid.UUID) ([]*entities.CascadeLink, error) {
	if m.findByTeamObjectiveFn != nil {
		return m.findByTeamObjectiveFn(ctx, teamObjID)
	}
	return []*entities.CascadeLink{}, nil
}
func (m *mockCascadeRepo) FindByCompanyObjective(ctx context.Context, companyObjID uuid.UUID) ([]*entities.CascadeLink, error) {
	if m.findByCompanyObjectiveFn != nil {
		return m.findByCompanyObjectiveFn(ctx, companyObjID)
	}
	return []*entities.CascadeLink{}, nil
}
func (m *mockCascadeRepo) CountByTeamObjective(ctx context.Context, teamObjID uuid.UUID) (int64, error) {
	if m.countByTeamObjectiveFn != nil {
		return m.countByTeamObjectiveFn(ctx, teamObjID)
	}
	return 0, nil
}
func (m *mockCascadeRepo) ExistsByPair(ctx context.Context, teamObjID, companyObjID uuid.UUID) (bool, error) {
	if m.existsByPairFn != nil {
		return m.existsByPairFn(ctx, teamObjID, companyObjID)
	}
	return false, nil
}
func (m *mockCascadeRepo) FindTeamObjectivesWithoutLinks(ctx context.Context, cycleID uuid.UUID) ([]*entities.Objective, error) {
	if m.findTeamObjectivesWithoutLinksFn != nil {
		return m.findTeamObjectivesWithoutLinksFn(ctx, cycleID)
	}
	return []*entities.Objective{}, nil
}

func newCascadeApp(cascadeRepo *mockCascadeRepo, objRepo *mockObjectiveRepo, krRepo *mockKRRepo) *fiber.App {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	ctrl := controllers.NewCascadeController(cascadeRepo, objRepo, krRepo)
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("claims", map[string]interface{}{"preferred_username": "admin"})
		return c.Next()
	})
	app.Post("/api/v1/objectives/:teamObjId/cascade-links", ctrl.Create)
	app.Get("/api/v1/objectives/:teamObjId/cascade-links", ctrl.List)
	app.Delete("/api/v1/objectives/:teamObjId/cascade-links/:linkId", ctrl.Delete)
	return app
}

func TestCascadeController_Create_Success(t *testing.T) {
	cycleID := uuid.New()
	teamObjID := uuid.New()
	companyObjID := uuid.New()
	companyKRID := uuid.New()

	objRepo := &mockObjectiveRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.Objective, error) {
			if id == teamObjID {
				return &entities.Objective{ID: teamObjID, ObjectiveType: "team", CycleID: cycleID}, nil
			}
			if id == companyObjID {
				return &entities.Objective{ID: companyObjID, ObjectiveType: "company", CycleID: cycleID}, nil
			}
			return nil, gorm.ErrRecordNotFound
		},
	}
	krRepo := &mockKRRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.KeyResult, error) {
			if id == companyKRID {
				return &entities.KeyResult{ID: companyKRID, ObjectiveID: companyObjID}, nil
			}
			return nil, gorm.ErrRecordNotFound
		},
	}
	app := newCascadeApp(&mockCascadeRepo{}, objRepo, krRepo)
	body := fmt.Sprintf(`{"company_kr_id":"%s"}`, companyKRID)
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/objectives/%s/cascade-links", teamObjID), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 201 {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}
}

func TestCascadeController_Create_DuplicatePair_Returns409(t *testing.T) {
	cycleID := uuid.New()
	teamObjID := uuid.New()
	companyObjID := uuid.New()
	companyKRID := uuid.New()

	objRepo := &mockObjectiveRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.Objective, error) {
			if id == teamObjID {
				return &entities.Objective{ID: teamObjID, ObjectiveType: "team", CycleID: cycleID}, nil
			}
			return &entities.Objective{ID: companyObjID, ObjectiveType: "company", CycleID: cycleID}, nil
		},
	}
	krRepo := &mockKRRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.KeyResult, error) {
			return &entities.KeyResult{ID: companyKRID, ObjectiveID: companyObjID}, nil
		},
	}
	cascadeRepo := &mockCascadeRepo{
		existsByPairFn: func(ctx context.Context, tid, cid uuid.UUID) (bool, error) {
			return true, nil
		},
	}
	app := newCascadeApp(cascadeRepo, objRepo, krRepo)
	body := fmt.Sprintf(`{"company_kr_id":"%s"}`, companyKRID)
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/objectives/%s/cascade-links", teamObjID), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 409 {
		t.Fatalf("expected 409, got %d", resp.StatusCode)
	}
}

func TestCascadeController_Delete_LastLink_Returns409(t *testing.T) {
	teamObjID := uuid.New()
	linkID := uuid.New()
	cascadeRepo := &mockCascadeRepo{
		countByTeamObjectiveFn: func(ctx context.Context, id uuid.UUID) (int64, error) {
			return 1, nil
		},
	}
	app := newCascadeApp(cascadeRepo, &mockObjectiveRepo{}, &mockKRRepo{})
	resp, _ := app.Test(httptest.NewRequest("DELETE", fmt.Sprintf("/api/v1/objectives/%s/cascade-links/%s", teamObjID, linkID), nil))
	if resp.StatusCode != 409 {
		t.Fatalf("expected 409, got %d", resp.StatusCode)
	}
}

func TestCascadeController_Delete_Success(t *testing.T) {
	teamObjID := uuid.New()
	linkID := uuid.New()
	cascadeRepo := &mockCascadeRepo{
		countByTeamObjectiveFn: func(ctx context.Context, id uuid.UUID) (int64, error) {
			return 3, nil
		},
	}
	app := newCascadeApp(cascadeRepo, &mockObjectiveRepo{}, &mockKRRepo{})
	resp, _ := app.Test(httptest.NewRequest("DELETE", fmt.Sprintf("/api/v1/objectives/%s/cascade-links/%s", teamObjID, linkID), nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestCascadeController_List_ReturnsList(t *testing.T) {
	teamObjID := uuid.New()
	cascadeRepo := &mockCascadeRepo{
		findByTeamObjectiveFn: func(ctx context.Context, id uuid.UUID) ([]*entities.CascadeLink, error) {
			return []*entities.CascadeLink{
				{ID: uuid.New(), TeamObjectiveID: id, CompanyKRTitle: "Reach $1M ARR"},
			}, nil
		},
	}
	app := newCascadeApp(cascadeRepo, &mockObjectiveRepo{}, &mockKRRepo{})
	resp, _ := app.Test(httptest.NewRequest("GET", fmt.Sprintf("/api/v1/objectives/%s/cascade-links", teamObjID), nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}
