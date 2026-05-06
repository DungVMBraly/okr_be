package controllers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/BralyVN/okrs-api/controllers"
	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// mockObjectiveRepo implements port.IObjectiveRepository
type mockObjectiveRepo struct {
	createFn                    func(ctx context.Context, obj *entities.Objective) error
	findByIDFn                  func(ctx context.Context, id uuid.UUID) (*entities.Objective, error)
	findByCycleFn               func(ctx context.Context, cycleID uuid.UUID, objType string, teamID *uuid.UUID) ([]*entities.Objective, error)
	findOrphanTeamObjectivesFn  func(ctx context.Context, cycleID uuid.UUID) ([]*entities.Objective, error)
	updateFn                    func(ctx context.Context, obj *entities.Objective) error
	deleteFn                    func(ctx context.Context, id uuid.UUID) error
	calculateProgressFn         func(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]float64, error)
	getCascadeLinksFn           func(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID][]entities.CompanyLinkSummary, error)
}

func (m *mockObjectiveRepo) Create(ctx context.Context, obj *entities.Objective) error {
	if m.createFn != nil {
		return m.createFn(ctx, obj)
	}
	obj.ID = uuid.New()
	return nil
}
func (m *mockObjectiveRepo) FindByID(ctx context.Context, id uuid.UUID) (*entities.Objective, error) {
	if m.findByIDFn != nil {
		return m.findByIDFn(ctx, id)
	}
	return nil, gorm.ErrRecordNotFound
}
func (m *mockObjectiveRepo) FindByCycle(ctx context.Context, cycleID uuid.UUID, objType string, teamID *uuid.UUID) ([]*entities.Objective, error) {
	if m.findByCycleFn != nil {
		return m.findByCycleFn(ctx, cycleID, objType, teamID)
	}
	return []*entities.Objective{}, nil
}
func (m *mockObjectiveRepo) FindOrphanTeamObjectives(ctx context.Context, cycleID uuid.UUID) ([]*entities.Objective, error) {
	if m.findOrphanTeamObjectivesFn != nil {
		return m.findOrphanTeamObjectivesFn(ctx, cycleID)
	}
	return []*entities.Objective{}, nil
}
func (m *mockObjectiveRepo) GetCascadeLinks(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID][]entities.CompanyLinkSummary, error) {
	if m.getCascadeLinksFn != nil {
		return m.getCascadeLinksFn(ctx, ids)
	}
	return map[uuid.UUID][]entities.CompanyLinkSummary{}, nil
}
func (m *mockObjectiveRepo) Update(ctx context.Context, obj *entities.Objective) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, obj)
	}
	return nil
}
func (m *mockObjectiveRepo) Delete(ctx context.Context, id uuid.UUID) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}
func (m *mockObjectiveRepo) CalculateProgress(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]float64, error) {
	if m.calculateProgressFn != nil {
		return m.calculateProgressFn(ctx, ids)
	}
	return map[uuid.UUID]float64{}, nil
}
func (m *mockObjectiveRepo) CancelObjective(ctx context.Context, id uuid.UUID, actor, reason string) error {
	return nil
}

func newObjectiveApp(objRepo *mockObjectiveRepo, cycleRepo *mockCycleRepo) *fiber.App {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	ctrl := controllers.NewObjectiveController(objRepo, cycleRepo, &mockTeamRepo{})
	app.Use(func(c *fiber.Ctx) error {
		// Set admin role so team checks are bypassed in existing tests
		c.Locals("claims", map[string]interface{}{"username": "admin", "role_global": "admin-sso"})
		return c.Next()
	})
	app.Post("/api/v1/objectives", ctrl.Create)
	app.Get("/api/v1/objectives", ctrl.List)
	app.Get("/api/v1/objectives/:id", ctrl.GetByID)
	app.Put("/api/v1/objectives/:id", ctrl.Update)
	app.Delete("/api/v1/objectives/:id", ctrl.Delete)
	return app
}

func TestObjectiveController_Create_ActiveCycleSuccess(t *testing.T) {
	cycleID := uuid.New()
	cycleRepo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: cycleID, Status: "active"}, nil
		},
	}
	objRepo := &mockObjectiveRepo{}
	app := newObjectiveApp(objRepo, cycleRepo)

	body := fmt.Sprintf(`{"cycle_id":"%s","title":"Grow revenue","owner_username":"alice","objective_type":"company"}`, cycleID)
	req := httptest.NewRequest("POST", "/api/v1/objectives", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 201 {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}
}

func TestObjectiveController_Create_NonActiveCycle_Returns409(t *testing.T) {
	cycleID := uuid.New()
	cycleRepo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: cycleID, Status: "reviewing"}, nil
		},
	}
	app := newObjectiveApp(&mockObjectiveRepo{}, cycleRepo)
	body := fmt.Sprintf(`{"cycle_id":"%s","title":"T","owner_username":"a","objective_type":"company"}`, cycleID)
	req := httptest.NewRequest("POST", "/api/v1/objectives", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 409 {
		t.Fatalf("expected 409 for non-active cycle, got %d", resp.StatusCode)
	}
}

func TestObjectiveController_Create_DraftCycleAllowed(t *testing.T) {
	cycleID := uuid.New()
	cycleRepo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: cycleID, Status: "draft"}, nil
		},
	}
	app := newObjectiveApp(&mockObjectiveRepo{}, cycleRepo)
	body := fmt.Sprintf(`{"cycle_id":"%s","title":"T","owner_username":"a","objective_type":"company"}`, cycleID)
	req := httptest.NewRequest("POST", "/api/v1/objectives", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 201 {
		t.Fatalf("expected 201 for draft cycle (CanEditOKR=true), got %d", resp.StatusCode)
	}
}

func TestObjectiveController_List_ReturnsList(t *testing.T) {
	cycleID := uuid.New()
	cycleRepo := &mockCycleRepo{}
	objRepo := &mockObjectiveRepo{
		findByCycleFn: func(ctx context.Context, cid uuid.UUID, objType string, teamID *uuid.UUID) ([]*entities.Objective, error) {
			return []*entities.Objective{
				{ID: uuid.New(), CycleID: cid, Title: "Grow", ObjectiveType: "company", Status: "active"},
			}, nil
		},
	}
	app := newObjectiveApp(objRepo, cycleRepo)
	resp, _ := app.Test(httptest.NewRequest("GET", fmt.Sprintf("/api/v1/objectives?cycle_id=%s&type=company", cycleID), nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	b, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(b, &result)
	data := result["data"].([]interface{})
	if len(data) != 1 {
		t.Errorf("expected 1 objective, got %d", len(data))
	}
}

func TestObjectiveController_Delete_ReviewingCycle_Returns409(t *testing.T) {
	objID := uuid.New()
	cycleID := uuid.New()
	objRepo := &mockObjectiveRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.Objective, error) {
			return &entities.Objective{ID: objID, CycleID: cycleID, Status: "active"}, nil
		},
	}
	cycleRepo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: cycleID, Status: "reviewing"}, nil
		},
	}
	app := newObjectiveApp(objRepo, cycleRepo)
	resp, _ := app.Test(httptest.NewRequest("DELETE", fmt.Sprintf("/api/v1/objectives/%s", objID), nil))
	if resp.StatusCode != 409 {
		t.Fatalf("expected 409, got %d", resp.StatusCode)
	}
}

func TestObjectiveController_Delete_ActiveCycle_Success(t *testing.T) {
	objID := uuid.New()
	cycleID := uuid.New()
	objRepo := &mockObjectiveRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.Objective, error) {
			return &entities.Objective{ID: objID, CycleID: cycleID, Status: "active"}, nil
		},
	}
	cycleRepo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: cycleID, Status: "active"}, nil
		},
	}
	app := newObjectiveApp(objRepo, cycleRepo)
	resp, _ := app.Test(httptest.NewRequest("DELETE", fmt.Sprintf("/api/v1/objectives/%s", objID), nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestObjectiveController_GetByID_Success(t *testing.T) {
	objID := uuid.New()
	cycleRepo := &mockCycleRepo{}
	objRepo := &mockObjectiveRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.Objective, error) {
			return &entities.Objective{ID: objID, Title: "Grow", Status: "active"}, nil
		},
	}
	app := newObjectiveApp(objRepo, cycleRepo)
	resp, _ := app.Test(httptest.NewRequest("GET", fmt.Sprintf("/api/v1/objectives/%s", objID), nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestObjectiveController_GetByID_NotFound(t *testing.T) {
	app := newObjectiveApp(&mockObjectiveRepo{}, &mockCycleRepo{})
	resp, _ := app.Test(httptest.NewRequest("GET", fmt.Sprintf("/api/v1/objectives/%s", uuid.New()), nil))
	if resp.StatusCode != 404 {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

func TestObjectiveController_List_Orphan_ReturnsOrphans(t *testing.T) {
	cycleID := uuid.New()
	orphanID := uuid.New()
	objRepo := &mockObjectiveRepo{
		findOrphanTeamObjectivesFn: func(ctx context.Context, cid uuid.UUID) ([]*entities.Objective, error) {
			return []*entities.Objective{
				{ID: orphanID, CycleID: cid, Title: "Unlinked", ObjectiveType: "team", Status: "active"},
			}, nil
		},
	}
	app := newObjectiveApp(objRepo, &mockCycleRepo{})
	resp, _ := app.Test(httptest.NewRequest("GET", fmt.Sprintf("/api/v1/objectives?cycle_id=%s&type=team&orphan=true", cycleID), nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	b, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(b, &result)
	data := result["data"].([]interface{})
	if len(data) != 1 {
		t.Errorf("expected 1 orphan, got %d", len(data))
	}
}

func TestObjectiveController_List_Orphan_WrongType_Returns400(t *testing.T) {
	cycleID := uuid.New()
	app := newObjectiveApp(&mockObjectiveRepo{}, &mockCycleRepo{})
	resp, _ := app.Test(httptest.NewRequest("GET", fmt.Sprintf("/api/v1/objectives?cycle_id=%s&type=company&orphan=true", cycleID), nil))
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400 for orphan=true with type=company, got %d", resp.StatusCode)
	}
}
