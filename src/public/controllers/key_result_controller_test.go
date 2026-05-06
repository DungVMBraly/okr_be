package controllers_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/BralyVN/okrs-api/controllers"
	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// mockKRRepo implements port.IKeyResultRepository
type mockKRRepo struct {
	createFn                 func(ctx context.Context, kr *entities.KeyResult) error
	findByIDFn               func(ctx context.Context, id uuid.UUID) (*entities.KeyResult, error)
	findByObjectiveFn        func(ctx context.Context, objectiveID uuid.UUID) ([]*entities.KeyResult, error)
	updateFn                 func(ctx context.Context, kr *entities.KeyResult) error
	deleteFn                 func(ctx context.Context, id uuid.UUID) error
	getLatestProgressFn      func(ctx context.Context, krID uuid.UUID) (int, error)
	getLatestProgressBatchFn func(ctx context.Context, krIDs []uuid.UUID) (map[uuid.UUID]int, error)
	hasAnyCheckinBatchFn     func(ctx context.Context, krIDs []uuid.UUID) (map[uuid.UUID]bool, error)
}

func (m *mockKRRepo) Create(ctx context.Context, kr *entities.KeyResult) error {
	if m.createFn != nil {
		return m.createFn(ctx, kr)
	}
	kr.ID = uuid.New()
	return nil
}
func (m *mockKRRepo) FindByID(ctx context.Context, id uuid.UUID) (*entities.KeyResult, error) {
	if m.findByIDFn != nil {
		return m.findByIDFn(ctx, id)
	}
	return nil, gorm.ErrRecordNotFound
}
func (m *mockKRRepo) FindByObjective(ctx context.Context, objectiveID uuid.UUID) ([]*entities.KeyResult, error) {
	if m.findByObjectiveFn != nil {
		return m.findByObjectiveFn(ctx, objectiveID)
	}
	return []*entities.KeyResult{}, nil
}
func (m *mockKRRepo) Update(ctx context.Context, kr *entities.KeyResult) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, kr)
	}
	return nil
}
func (m *mockKRRepo) Delete(ctx context.Context, id uuid.UUID) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}
func (m *mockKRRepo) GetLatestProgress(ctx context.Context, krID uuid.UUID) (int, error) {
	if m.getLatestProgressFn != nil {
		return m.getLatestProgressFn(ctx, krID)
	}
	return 0, nil
}
func (m *mockKRRepo) GetLatestProgressBatch(ctx context.Context, krIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	if m.getLatestProgressBatchFn != nil {
		return m.getLatestProgressBatchFn(ctx, krIDs)
	}
	return map[uuid.UUID]int{}, nil
}
func (m *mockKRRepo) HasAnyCheckinBatch(ctx context.Context, krIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
	if m.hasAnyCheckinBatchFn != nil {
		return m.hasAnyCheckinBatchFn(ctx, krIDs)
	}
	return map[uuid.UUID]bool{}, nil
}
func (m *mockKRRepo) FindAssignedToUser(ctx context.Context, username string, cycleID uuid.UUID) ([]*entities.KeyResult, error) {
	return []*entities.KeyResult{}, nil
}
func (m *mockKRRepo) CancelKeyResult(ctx context.Context, id uuid.UUID, actor, reason string) error {
	return nil
}

func newKRApp(krRepo *mockKRRepo, objRepo *mockObjectiveRepo, cycleRepo *mockCycleRepo) *fiber.App {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	ctrl := controllers.NewKeyResultController(krRepo, objRepo, cycleRepo)
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("claims", map[string]interface{}{"preferred_username": "admin"})
		return c.Next()
	})
	app.Post("/api/v1/objectives/:id/key-results", ctrl.Create)
	app.Get("/api/v1/objectives/:id/key-results", ctrl.List)
	app.Get("/api/v1/key-results/:id", ctrl.GetByID)
	app.Put("/api/v1/key-results/:id", ctrl.Update)
	app.Delete("/api/v1/key-results/:id", ctrl.Delete)
	return app
}

func TestKRController_Create_ActiveCycleSuccess(t *testing.T) {
	objID := uuid.New()
	cycleID := uuid.New()
	objRepo := &mockObjectiveRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.Objective, error) {
			return &entities.Objective{ID: objID, CycleID: cycleID}, nil
		},
	}
	cycleRepo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: cycleID, Status: "active"}, nil
		},
	}
	app := newKRApp(&mockKRRepo{}, objRepo, cycleRepo)
	body := `{"title":"Increase NPS","owner_username":"alice"}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/objectives/%s/key-results", objID), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 201 {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}
}

func TestKRController_Create_NonActiveCycle_Returns409(t *testing.T) {
	objID := uuid.New()
	cycleID := uuid.New()
	objRepo := &mockObjectiveRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.Objective, error) {
			return &entities.Objective{ID: objID, CycleID: cycleID}, nil
		},
	}
	cycleRepo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: cycleID, Status: "reviewing"}, nil
		},
	}
	app := newKRApp(&mockKRRepo{}, objRepo, cycleRepo)
	body := `{"title":"T","owner_username":"a"}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/objectives/%s/key-results", objID), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 409 {
		t.Fatalf("expected 409, got %d", resp.StatusCode)
	}
}

func TestKRController_List_WithProgress(t *testing.T) {
	objID := uuid.New()
	krID := uuid.New()
	krRepo := &mockKRRepo{
		findByObjectiveFn: func(ctx context.Context, objectiveID uuid.UUID) ([]*entities.KeyResult, error) {
			return []*entities.KeyResult{{ID: krID, ObjectiveID: objectiveID, Title: "KR1"}}, nil
		},
		getLatestProgressBatchFn: func(ctx context.Context, krIDs []uuid.UUID) (map[uuid.UUID]int, error) {
			return map[uuid.UUID]int{krID: 50}, nil
		},
		hasAnyCheckinBatchFn: func(ctx context.Context, krIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
			return map[uuid.UUID]bool{krID: true}, nil
		},
	}
	app := newKRApp(krRepo, &mockObjectiveRepo{}, &mockCycleRepo{})
	resp, _ := app.Test(httptest.NewRequest("GET", fmt.Sprintf("/api/v1/objectives/%s/key-results", objID), nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestKRController_Delete_ReviewingCycle_Returns409(t *testing.T) {
	krID := uuid.New()
	objID := uuid.New()
	cycleID := uuid.New()
	krRepo := &mockKRRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.KeyResult, error) {
			return &entities.KeyResult{ID: krID, ObjectiveID: objID}, nil
		},
	}
	objRepo := &mockObjectiveRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.Objective, error) {
			return &entities.Objective{ID: objID, CycleID: cycleID}, nil
		},
	}
	cycleRepo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: cycleID, Status: "reviewing"}, nil
		},
	}
	app := newKRApp(krRepo, objRepo, cycleRepo)
	resp, _ := app.Test(httptest.NewRequest("DELETE", fmt.Sprintf("/api/v1/key-results/%s", krID), nil))
	if resp.StatusCode != 409 {
		t.Fatalf("expected 409, got %d", resp.StatusCode)
	}
}

func TestKRController_Delete_ActiveCycle_Success(t *testing.T) {
	krID := uuid.New()
	objID := uuid.New()
	cycleID := uuid.New()
	krRepo := &mockKRRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.KeyResult, error) {
			return &entities.KeyResult{ID: krID, ObjectiveID: objID}, nil
		},
	}
	objRepo := &mockObjectiveRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.Objective, error) {
			return &entities.Objective{ID: objID, CycleID: cycleID}, nil
		},
	}
	cycleRepo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: cycleID, Status: "active"}, nil
		},
	}
	app := newKRApp(krRepo, objRepo, cycleRepo)
	resp, _ := app.Test(httptest.NewRequest("DELETE", fmt.Sprintf("/api/v1/key-results/%s", krID), nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestKRController_GetByID_NotFound(t *testing.T) {
	app := newKRApp(&mockKRRepo{}, &mockObjectiveRepo{}, &mockCycleRepo{})
	resp, _ := app.Test(httptest.NewRequest("GET", fmt.Sprintf("/api/v1/key-results/%s", uuid.New()), nil))
	if resp.StatusCode != 404 {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}
