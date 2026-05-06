package controllers_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/BralyVN/okrs-api/controllers"
	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/BralyVN/optima-enduser-backend-core/port"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type mockCheckinRepo struct {
	createFn                       func(ctx context.Context, c *entities.Checkin) error
	findByKRFn                     func(ctx context.Context, krID uuid.UUID) ([]*entities.Checkin, error)
	getLatestProgressByKRFn        func(ctx context.Context, krID uuid.UUID) (int, error)
	getLatestProgressBatchFn       func(ctx context.Context, krIDs []uuid.UUID) (map[uuid.UUID]int, error)
	getLastCheckinAtBatchFn        func(ctx context.Context, krIDs []uuid.UUID) (map[uuid.UUID]*time.Time, error)
	getWeeklyProgressByObjectiveFn func(ctx context.Context, objectiveID, cycleID uuid.UUID) ([]port.WeeklyProgress, error)
	countByCycleAndKRFn            func(ctx context.Context, cycleID, krID uuid.UUID) (int64, error)
}

func (m *mockCheckinRepo) Create(ctx context.Context, c *entities.Checkin) error {
	if m.createFn != nil {
		return m.createFn(ctx, c)
	}
	c.ID = uuid.New()
	c.CreatedAt = time.Now()
	return nil
}
func (m *mockCheckinRepo) FindByKR(ctx context.Context, krID uuid.UUID) ([]*entities.Checkin, error) {
	if m.findByKRFn != nil {
		return m.findByKRFn(ctx, krID)
	}
	return []*entities.Checkin{}, nil
}
func (m *mockCheckinRepo) GetLatestProgressByKR(ctx context.Context, krID uuid.UUID) (int, error) {
	if m.getLatestProgressByKRFn != nil {
		return m.getLatestProgressByKRFn(ctx, krID)
	}
	return 0, nil
}
func (m *mockCheckinRepo) GetLatestProgressBatch(ctx context.Context, krIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	if m.getLatestProgressBatchFn != nil {
		return m.getLatestProgressBatchFn(ctx, krIDs)
	}
	return map[uuid.UUID]int{}, nil
}
func (m *mockCheckinRepo) GetWeeklyProgressByObjective(ctx context.Context, objectiveID, cycleID uuid.UUID) ([]port.WeeklyProgress, error) {
	if m.getWeeklyProgressByObjectiveFn != nil {
		return m.getWeeklyProgressByObjectiveFn(ctx, objectiveID, cycleID)
	}
	return []port.WeeklyProgress{}, nil
}
func (m *mockCheckinRepo) GetLastCheckinAtBatch(ctx context.Context, krIDs []uuid.UUID) (map[uuid.UUID]*time.Time, error) {
	if m.getLastCheckinAtBatchFn != nil {
		return m.getLastCheckinAtBatchFn(ctx, krIDs)
	}
	return map[uuid.UUID]*time.Time{}, nil
}
func (m *mockCheckinRepo) CountByCycleAndKR(ctx context.Context, cycleID, krID uuid.UUID) (int64, error) {
	if m.countByCycleAndKRFn != nil {
		return m.countByCycleAndKRFn(ctx, cycleID, krID)
	}
	return 0, nil
}

func newCheckinApp(checkinRepo *mockCheckinRepo, krRepo *mockKRRepo, objRepo *mockObjectiveRepo, cycleRepo *mockCycleRepo) *fiber.App {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	ctrl := controllers.NewCheckinController(checkinRepo, krRepo, objRepo, cycleRepo)
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("claims", map[string]interface{}{"username": "alice"})
		return c.Next()
	})
	app.Post("/api/v1/key-results/:id/checkins", ctrl.SubmitCheckin)
	app.Get("/api/v1/key-results/:id/checkins", ctrl.ListCheckins)
	return app
}

func TestCheckinController_Submit_Success(t *testing.T) {
	cycleID := uuid.New()
	objID := uuid.New()
	krID := uuid.New()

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
			return &entities.OKRCycle{ID: cycleID, Status: "active", StartDate: time.Now().AddDate(0, -1, 0)}, nil
		},
	}

	app := newCheckinApp(&mockCheckinRepo{}, krRepo, objRepo, cycleRepo)
	body := `{"progress":65,"note":"On track"}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/key-results/%s/checkins", krID), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 201 {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected 201, got %d: %s", resp.StatusCode, string(b))
	}
}

func TestCheckinController_Submit_InvalidProgress_Returns400(t *testing.T) {
	cycleID := uuid.New()
	objID := uuid.New()
	krID := uuid.New()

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
			return &entities.OKRCycle{ID: cycleID, Status: "active", StartDate: time.Now()}, nil
		},
	}

	app := newCheckinApp(&mockCheckinRepo{}, krRepo, objRepo, cycleRepo)
	body := `{"progress":150}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/key-results/%s/checkins", krID), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400 for progress=150, got %d", resp.StatusCode)
	}
}

func TestCheckinController_Submit_InactiveCycle_Returns409(t *testing.T) {
	cycleID := uuid.New()
	objID := uuid.New()
	krID := uuid.New()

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

	app := newCheckinApp(&mockCheckinRepo{}, krRepo, objRepo, cycleRepo)
	body := `{"progress":50}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/key-results/%s/checkins", krID), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 409 {
		t.Fatalf("expected 409 for reviewing cycle, got %d", resp.StatusCode)
	}
}

func TestCheckinController_Submit_KRNotFound_Returns404(t *testing.T) {
	krRepo := &mockKRRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.KeyResult, error) {
			return nil, gorm.ErrRecordNotFound
		},
	}
	app := newCheckinApp(&mockCheckinRepo{}, krRepo, &mockObjectiveRepo{}, &mockCycleRepo{})
	body := `{"progress":50}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/key-results/%s/checkins", uuid.New()), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 404 {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

func TestCheckinController_Submit_EmptyNote_Success(t *testing.T) {
	cycleID := uuid.New()
	objID := uuid.New()
	krID := uuid.New()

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
			return &entities.OKRCycle{ID: cycleID, Status: "active", StartDate: time.Now()}, nil
		},
	}

	app := newCheckinApp(&mockCheckinRepo{}, krRepo, objRepo, cycleRepo)
	body := `{"progress":30}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/key-results/%s/checkins", krID), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 201 {
		t.Fatalf("expected 201 for empty note, got %d", resp.StatusCode)
	}
}
