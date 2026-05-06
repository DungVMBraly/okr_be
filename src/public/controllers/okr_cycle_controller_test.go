package controllers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/BralyVN/okrs-api/controllers"
	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/BralyVN/optima-enduser-backend-core/port"
	"github.com/google/uuid"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// mockCycleRepo implements port.IOKRCycleRepository
type mockCycleRepo struct {
	createFn                        func(ctx context.Context, cycle *entities.OKRCycle) error
	findByIDFn                      func(ctx context.Context, id uuid.UUID) (*entities.OKRCycle, error)
	findAllFn                       func(ctx context.Context) ([]*entities.OKRCycle, error)
	findByStatusFn                  func(ctx context.Context, status string) ([]*entities.OKRCycle, error)
	findActiveFn                    func(ctx context.Context) (*entities.OKRCycle, error)
	updateFn                        func(ctx context.Context, cycle *entities.OKRCycle) error
	updateStatusFn                  func(ctx context.Context, id uuid.UUID, newStatus, updatedBy string) error
	deleteFn                        func(ctx context.Context, id uuid.UUID) error
	existsByYearQuarterFn           func(ctx context.Context, year, quarter int, excludeID *uuid.UUID) (bool, error)
	transitionWithAuditFn           func(ctx context.Context, id uuid.UUID, newStatus, updatedBy, reason, oldStatus string) error
	reopenWithSnapshotSupersedeFn   func(ctx context.Context, cycleID uuid.UUID, reason, updatedBy string) error
	cancelWithCascadeFn             func(ctx context.Context, cycleID uuid.UUID, updatedBy string) error
}

func (m *mockCycleRepo) Create(ctx context.Context, cycle *entities.OKRCycle) error {
	if m.createFn != nil {
		return m.createFn(ctx, cycle)
	}
	cycle.ID = uuid.New()
	return nil
}
func (m *mockCycleRepo) FindByID(ctx context.Context, id uuid.UUID) (*entities.OKRCycle, error) {
	if m.findByIDFn != nil {
		return m.findByIDFn(ctx, id)
	}
	return nil, gorm.ErrRecordNotFound
}
func (m *mockCycleRepo) FindAll(ctx context.Context) ([]*entities.OKRCycle, error) {
	if m.findAllFn != nil {
		return m.findAllFn(ctx)
	}
	return []*entities.OKRCycle{}, nil
}
func (m *mockCycleRepo) FindByStatus(ctx context.Context, status string) ([]*entities.OKRCycle, error) {
	if m.findByStatusFn != nil {
		return m.findByStatusFn(ctx, status)
	}
	return []*entities.OKRCycle{}, nil
}
func (m *mockCycleRepo) FindActive(ctx context.Context) (*entities.OKRCycle, error) {
	if m.findActiveFn != nil {
		return m.findActiveFn(ctx)
	}
	return nil, nil
}
func (m *mockCycleRepo) Update(ctx context.Context, cycle *entities.OKRCycle) error {
	if m.updateFn != nil {
		return m.updateFn(ctx, cycle)
	}
	return nil
}
func (m *mockCycleRepo) UpdateStatus(ctx context.Context, id uuid.UUID, newStatus, updatedBy string) error {
	if m.updateStatusFn != nil {
		return m.updateStatusFn(ctx, id, newStatus, updatedBy)
	}
	return nil
}
func (m *mockCycleRepo) Delete(ctx context.Context, id uuid.UUID) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}
func (m *mockCycleRepo) ExistsByYearQuarter(ctx context.Context, year, quarter int, excludeID *uuid.UUID) (bool, error) {
	if m.existsByYearQuarterFn != nil {
		return m.existsByYearQuarterFn(ctx, year, quarter, excludeID)
	}
	return false, nil
}

func (m *mockCycleRepo) TransitionWithAudit(ctx context.Context, id uuid.UUID, newStatus, updatedBy, reason, oldStatus string) error {
	if m.transitionWithAuditFn != nil {
		return m.transitionWithAuditFn(ctx, id, newStatus, updatedBy, reason, oldStatus)
	}
	return nil
}

func (m *mockCycleRepo) ReopenWithSnapshotSupersede(ctx context.Context, cycleID uuid.UUID, reason, updatedBy string) error {
	if m.reopenWithSnapshotSupersedeFn != nil {
		return m.reopenWithSnapshotSupersedeFn(ctx, cycleID, reason, updatedBy)
	}
	return nil
}

func (m *mockCycleRepo) CancelWithCascade(ctx context.Context, cycleID uuid.UUID, updatedBy string) error {
	if m.cancelWithCascadeFn != nil {
		return m.cancelWithCascadeFn(ctx, cycleID, updatedBy)
	}
	return nil
}

// mockAuditRepo implements port.IAuditLogRepository for testing
type mockAuditRepo struct{}

func (m *mockAuditRepo) Create(ctx context.Context, log *entities.AuditLog) error { return nil }
func (m *mockAuditRepo) FindByEntity(ctx context.Context, entityType string, entityID uuid.UUID) ([]*entities.AuditLog, error) {
	return []*entities.AuditLog{}, nil
}
func (m *mockAuditRepo) FindByCycleID(ctx context.Context, cycleID uuid.UUID) ([]*entities.AuditLog, error) {
	return []*entities.AuditLog{}, nil
}

// mockSnapshotRepo implements port.IFinalSnapshotRepository for testing
type mockSnapshotRepo struct{}

func (m *mockSnapshotRepo) SupersedeActiveByCycle(ctx context.Context, cycleID uuid.UUID, updatedBy string) error {
	return nil
}
func (m *mockSnapshotRepo) CreateFullSnapshot(ctx context.Context, cycleID uuid.UUID, actor string, objectives []*entities.Objective, krs map[uuid.UUID][]*entities.KeyResult, progressMap map[uuid.UUID]int, checkinCountMap map[uuid.UUID]int64, weeklyProgressMap map[uuid.UUID][]port.WeeklyProgress) (*uuid.UUID, error) {
	id := uuid.New()
	return &id, nil
}
func (m *mockSnapshotRepo) UpdateCycleSnapshotID(ctx context.Context, cycleID, snapshotID uuid.UUID) error {
	return nil
}
func (m *mockSnapshotRepo) FindByID(ctx context.Context, id uuid.UUID) (*entities.FinalSnapshotDetail, error) {
	return nil, gorm.ErrRecordNotFound
}

func newCycleApp(repo *mockCycleRepo) *fiber.App {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	ctrl := controllers.NewOKRCycleController(repo, &mockAuditRepo{}, &mockSnapshotRepo{}, &mockObjectiveRepo{}, &mockKRRepo{}, &mockCheckinRepo{})
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("claims", map[string]interface{}{"username": "admin"})
		return c.Next()
	})
	app.Get("/api/v1/okr-cycles", ctrl.List)
	app.Post("/api/v1/okr-cycles", ctrl.Create)
	app.Get("/api/v1/okr-cycles/:id", ctrl.GetByID)
	app.Put("/api/v1/okr-cycles/:id", ctrl.Update)
	app.Delete("/api/v1/okr-cycles/:id", ctrl.Delete)
	app.Post("/api/v1/okr-cycles/:id/transition", ctrl.Transition)
	return app
}

func TestOKRCycleController_Create_Success(t *testing.T) {
	repo := &mockCycleRepo{}
	app := newCycleApp(repo)

	body := `{"name":"Q1 2026","year":2026,"quarter":1,"start_date":"2026-01-01","end_date":"2026-03-31"}`
	req := httptest.NewRequest("POST", "/api/v1/okr-cycles", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 201 {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}
	b, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(b, &result)
	data := result["data"].(map[string]interface{})
	if data["status"] != "draft" {
		t.Errorf("expected status=draft, got %v", data["status"])
	}
}

func TestOKRCycleController_Create_InvalidQuarter(t *testing.T) {
	app := newCycleApp(&mockCycleRepo{})
	body := `{"name":"Bad","year":2026,"quarter":5,"start_date":"2026-01-01","end_date":"2026-03-31"}`
	req := httptest.NewRequest("POST", "/api/v1/okr-cycles", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestOKRCycleController_Create_EndDateBeforeStart(t *testing.T) {
	app := newCycleApp(&mockCycleRepo{})
	body := `{"name":"Bad","year":2026,"quarter":1,"start_date":"2026-03-31","end_date":"2026-01-01"}`
	req := httptest.NewRequest("POST", "/api/v1/okr-cycles", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestOKRCycleController_Create_DuplicateYearQuarter(t *testing.T) {
	repo := &mockCycleRepo{
		existsByYearQuarterFn: func(ctx context.Context, year, quarter int, excludeID *uuid.UUID) (bool, error) {
			return true, nil
		},
	}
	app := newCycleApp(repo)
	body := `{"name":"Q1","year":2026,"quarter":1,"start_date":"2026-01-01","end_date":"2026-03-31"}`
	req := httptest.NewRequest("POST", "/api/v1/okr-cycles", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 409 {
		t.Fatalf("expected 409, got %d", resp.StatusCode)
	}
}

func TestOKRCycleController_List_ReturnsAll(t *testing.T) {
	repo := &mockCycleRepo{
		findAllFn: func(ctx context.Context) ([]*entities.OKRCycle, error) {
			return []*entities.OKRCycle{
				{ID: uuid.New(), Name: "Q1 2026", Year: 2026, Quarter: 1, Status: "draft"},
			}, nil
		},
	}
	app := newCycleApp(repo)
	resp, _ := app.Test(httptest.NewRequest("GET", "/api/v1/okr-cycles", nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	b, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(b, &result)
	data := result["data"].([]interface{})
	if len(data) != 1 {
		t.Errorf("expected 1 cycle, got %d", len(data))
	}
}

func TestOKRCycleController_GetByID_Success(t *testing.T) {
	id := uuid.New()
	repo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, i uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: id, Name: "Q1", Status: "draft"}, nil
		},
	}
	app := newCycleApp(repo)
	resp, _ := app.Test(httptest.NewRequest("GET", fmt.Sprintf("/api/v1/okr-cycles/%s", id), nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestOKRCycleController_GetByID_NotFound(t *testing.T) {
	app := newCycleApp(&mockCycleRepo{})
	resp, _ := app.Test(httptest.NewRequest("GET", fmt.Sprintf("/api/v1/okr-cycles/%s", uuid.New()), nil))
	if resp.StatusCode != 404 {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

func TestOKRCycleController_Update_DraftSuccess(t *testing.T) {
	id := uuid.New()
	repo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, i uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: id, Name: "Q1", Year: 2026, Quarter: 1, Status: "draft"}, nil
		},
	}
	app := newCycleApp(repo)
	body := `{"name":"Q1 Updated"}`
	req := httptest.NewRequest("PUT", fmt.Sprintf("/api/v1/okr-cycles/%s", id), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestOKRCycleController_Update_ActiveReturns409(t *testing.T) {
	id := uuid.New()
	repo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, i uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: id, Status: "active"}, nil
		},
	}
	app := newCycleApp(repo)
	body := `{"name":"Updated"}`
	req := httptest.NewRequest("PUT", fmt.Sprintf("/api/v1/okr-cycles/%s", id), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 409 {
		t.Fatalf("expected 409, got %d", resp.StatusCode)
	}
}

func TestOKRCycleController_Delete_Success(t *testing.T) {
	id := uuid.New()
	repo := &mockCycleRepo{
		deleteFn: func(ctx context.Context, i uuid.UUID) error { return nil },
	}
	app := newCycleApp(repo)
	resp, _ := app.Test(httptest.NewRequest("DELETE", fmt.Sprintf("/api/v1/okr-cycles/%s", id), nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestOKRCycleController_Delete_NotFound(t *testing.T) {
	repo := &mockCycleRepo{
		deleteFn: func(ctx context.Context, i uuid.UUID) error { return gorm.ErrRecordNotFound },
	}
	app := newCycleApp(repo)
	resp, _ := app.Test(httptest.NewRequest("DELETE", fmt.Sprintf("/api/v1/okr-cycles/%s", uuid.New()), nil))
	if resp.StatusCode != 404 {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

func TestOKRCycleController_Transition_DraftToActive(t *testing.T) {
	id := uuid.New()
	repo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, i uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: id, Status: "draft"}, nil
		},
	}
	app := newCycleApp(repo)
	body := `{"status":"active"}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/okr-cycles/%s/transition", id), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestOKRCycleController_Transition_InvalidTransition(t *testing.T) {
	id := uuid.New()
	repo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, i uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: id, Status: "draft"}, nil
		},
	}
	app := newCycleApp(repo)
	body := `{"status":"closed"}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/okr-cycles/%s/transition", id), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 409 {
		t.Fatalf("expected 409, got %d", resp.StatusCode)
	}
}

func TestOKRCycleController_Transition_ActiveToCancelled(t *testing.T) {
	id := uuid.New()
	repo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, i uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: id, Status: "active"}, nil
		},
	}
	app := newCycleApp(repo)
	body := `{"status":"cancelled"}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/okr-cycles/%s/transition", id), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestOKRCycleController_Create_NoAuth(t *testing.T) {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	ctrl := controllers.NewOKRCycleController(&mockCycleRepo{}, &mockAuditRepo{}, &mockSnapshotRepo{}, &mockObjectiveRepo{}, &mockKRRepo{}, &mockCheckinRepo{})
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("claims", map[string]interface{}{})
		return c.Next()
	})
	app.Post("/api/v1/okr-cycles", ctrl.Create)

	body := `{"name":"Q1","year":2026,"quarter":1,"start_date":"2026-01-01","end_date":"2026-03-31"}`
	req := httptest.NewRequest("POST", "/api/v1/okr-cycles", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 401 {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestOKRCycleController_List_InvalidStatus(t *testing.T) {
	app := newCycleApp(&mockCycleRepo{})
	resp, _ := app.Test(httptest.NewRequest("GET", "/api/v1/okr-cycles?status=invalid", nil))
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400 for invalid status, got %d", resp.StatusCode)
	}
}

func TestOKRCycleController_List_FilterByStatus(t *testing.T) {
	repo := &mockCycleRepo{
		findByStatusFn: func(ctx context.Context, status string) ([]*entities.OKRCycle, error) {
			if status != "active" {
				return nil, errors.New("unexpected status")
			}
			return []*entities.OKRCycle{
				{ID: uuid.New(), Name: "Q1", Status: "active"},
			}, nil
		},
	}
	app := newCycleApp(repo)
	resp, _ := app.Test(httptest.NewRequest("GET", "/api/v1/okr-cycles?status=active", nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	b, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(b, &result)
	data := result["data"].([]interface{})
	if len(data) != 1 {
		t.Errorf("expected 1 active cycle, got %d", len(data))
	}
}

func TestOKRCycleController_Transition_CancelCascadeCalled(t *testing.T) {
	id := uuid.New()
	cascadeCalled := false
	repo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, i uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: id, Status: "active"}, nil
		},
		cancelWithCascadeFn: func(ctx context.Context, cycleID uuid.UUID, updatedBy string) error {
			cascadeCalled = true
			return nil
		},
	}
	app := newCycleApp(repo)
	body := `{"status":"cancelled"}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/okr-cycles/%s/transition", id), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if !cascadeCalled {
		t.Error("expected CancelWithCascade to be called")
	}
}

func TestOKRCycleController_Transition_ReopenWithReason(t *testing.T) {
	id := uuid.New()
	repo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, i uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: id, Status: "closed"}, nil
		},
	}
	app := newCycleApp(repo)
	body := `{"status":"active","reason":"Premature closure correction"}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/okr-cycles/%s/transition", id), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200 for reopen, got %d", resp.StatusCode)
	}
}

func TestOKRCycleController_Transition_ReopenNoReason(t *testing.T) {
	id := uuid.New()
	repo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, i uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: id, Status: "closed"}, nil
		},
	}
	app := newCycleApp(repo)
	body := `{"status":"active"}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/okr-cycles/%s/transition", id), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400 for reopen without reason, got %d", resp.StatusCode)
	}
}

func TestOKRCycleController_Transition_ReopenEmptyReason(t *testing.T) {
	id := uuid.New()
	repo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, i uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: id, Status: "closed"}, nil
		},
	}
	app := newCycleApp(repo)
	body := `{"status":"active","reason":"   "}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/okr-cycles/%s/transition", id), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400 for whitespace-only reason, got %d", resp.StatusCode)
	}
}

func TestOKRCycleController_Create_RepoError(t *testing.T) {
	repo := &mockCycleRepo{
		createFn: func(ctx context.Context, cycle *entities.OKRCycle) error {
			return errors.New("db error")
		},
	}
	app := newCycleApp(repo)
	body := `{"name":"Q1","year":2026,"quarter":1,"start_date":"2026-01-01","end_date":"2026-03-31"}`
	req := httptest.NewRequest("POST", "/api/v1/okr-cycles", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 500 {
		t.Fatalf("expected 500, got %d", resp.StatusCode)
	}
}
