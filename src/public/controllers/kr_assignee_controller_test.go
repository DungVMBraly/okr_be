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

type mockKRAssigneeRepo struct {
	addFn                    func(ctx context.Context, a *entities.KRAssignee) error
	findByIDFn               func(ctx context.Context, id uuid.UUID) (*entities.KRAssignee, error)
	findByKRFn               func(ctx context.Context, krID uuid.UUID) ([]*entities.KRAssignee, error)
	softDeleteFn             func(ctx context.Context, id uuid.UUID) error
	existsByKRAndUsernameFn  func(ctx context.Context, krID uuid.UUID, username string) (bool, error)
	isAssignedFn             func(ctx context.Context, krID uuid.UUID, username string) (bool, error)
}

func (m *mockKRAssigneeRepo) Add(ctx context.Context, a *entities.KRAssignee) error {
	if m.addFn != nil {
		return m.addFn(ctx, a)
	}
	a.ID = uuid.New()
	a.CreatedAt = time.Now()
	return nil
}
func (m *mockKRAssigneeRepo) FindByID(ctx context.Context, id uuid.UUID) (*entities.KRAssignee, error) {
	if m.findByIDFn != nil {
		return m.findByIDFn(ctx, id)
	}
	return nil, gorm.ErrRecordNotFound
}
func (m *mockKRAssigneeRepo) FindByKR(ctx context.Context, krID uuid.UUID) ([]*entities.KRAssignee, error) {
	if m.findByKRFn != nil {
		return m.findByKRFn(ctx, krID)
	}
	return []*entities.KRAssignee{}, nil
}
func (m *mockKRAssigneeRepo) SoftDelete(ctx context.Context, id uuid.UUID) error {
	if m.softDeleteFn != nil {
		return m.softDeleteFn(ctx, id)
	}
	return nil
}
func (m *mockKRAssigneeRepo) ExistsByKRAndUsername(ctx context.Context, krID uuid.UUID, username string) (bool, error) {
	if m.existsByKRAndUsernameFn != nil {
		return m.existsByKRAndUsernameFn(ctx, krID, username)
	}
	return false, nil
}
func (m *mockKRAssigneeRepo) IsAssigned(ctx context.Context, krID uuid.UUID, username string) (bool, error) {
	if m.isAssignedFn != nil {
		return m.isAssignedFn(ctx, krID, username)
	}
	return false, nil
}

func newKRAssigneeApp(assigneeRepo *mockKRAssigneeRepo, krRepo *mockKRRepo) *fiber.App {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	ctrl := controllers.NewKRAssigneeController(assigneeRepo, krRepo)
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("claims", map[string]interface{}{"preferred_username": "admin"})
		return c.Next()
	})
	app.Post("/api/v1/key-results/:id/assignees", ctrl.Add)
	app.Get("/api/v1/key-results/:id/assignees", ctrl.List)
	app.Delete("/api/v1/key-results/:id/assignees/:assigneeId", ctrl.Remove)
	return app
}

func TestKRAssigneeController_Add_Success(t *testing.T) {
	krID := uuid.New()
	krRepo := &mockKRRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.KeyResult, error) {
			return &entities.KeyResult{ID: krID}, nil
		},
	}
	app := newKRAssigneeApp(&mockKRAssigneeRepo{}, krRepo)
	body := `{"username":"alice"}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/key-results/%s/assignees", krID), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 201 {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}
}

func TestKRAssigneeController_Add_Duplicate_Returns409(t *testing.T) {
	krID := uuid.New()
	krRepo := &mockKRRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.KeyResult, error) {
			return &entities.KeyResult{ID: krID}, nil
		},
	}
	assigneeRepo := &mockKRAssigneeRepo{
		existsByKRAndUsernameFn: func(ctx context.Context, kid uuid.UUID, username string) (bool, error) {
			return true, nil
		},
	}
	app := newKRAssigneeApp(assigneeRepo, krRepo)
	body := `{"username":"alice"}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/key-results/%s/assignees", krID), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 409 {
		t.Fatalf("expected 409, got %d", resp.StatusCode)
	}
}

func TestKRAssigneeController_List_ReturnsList(t *testing.T) {
	krID := uuid.New()
	assigneeRepo := &mockKRAssigneeRepo{
		findByKRFn: func(ctx context.Context, kid uuid.UUID) ([]*entities.KRAssignee, error) {
			return []*entities.KRAssignee{
				{ID: uuid.New(), KrID: kid, Username: "alice"},
			}, nil
		},
	}
	app := newKRAssigneeApp(assigneeRepo, &mockKRRepo{})
	resp, _ := app.Test(httptest.NewRequest("GET", fmt.Sprintf("/api/v1/key-results/%s/assignees", krID), nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestKRAssigneeController_Remove_Success(t *testing.T) {
	krID := uuid.New()
	assigneeID := uuid.New()
	assigneeRepo := &mockKRAssigneeRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.KRAssignee, error) {
			return &entities.KRAssignee{ID: assigneeID, KrID: krID, Username: "alice"}, nil
		},
	}
	app := newKRAssigneeApp(assigneeRepo, &mockKRRepo{})
	resp, _ := app.Test(httptest.NewRequest("DELETE", fmt.Sprintf("/api/v1/key-results/%s/assignees/%s", krID, assigneeID), nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestKRAssigneeController_Remove_WrongKR_Returns404(t *testing.T) {
	krID := uuid.New()
	otherKRID := uuid.New()
	assigneeID := uuid.New()
	assigneeRepo := &mockKRAssigneeRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.KRAssignee, error) {
			return &entities.KRAssignee{ID: assigneeID, KrID: otherKRID, Username: "alice"}, nil
		},
	}
	app := newKRAssigneeApp(assigneeRepo, &mockKRRepo{})
	resp, _ := app.Test(httptest.NewRequest("DELETE", fmt.Sprintf("/api/v1/key-results/%s/assignees/%s", krID, assigneeID), nil))
	if resp.StatusCode != 404 {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}
