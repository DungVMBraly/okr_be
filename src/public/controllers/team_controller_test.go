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

// newTeamApp builds a Fiber app wired with TeamController and a test-user claims injector.
func newTeamApp(repo *mockTeamRepo) *fiber.App {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	ctrl := controllers.NewTeamController(repo)

	app.Use(func(c *fiber.Ctx) error {
		c.Locals("claims", map[string]interface{}{"username": "testuser"})
		return c.Next()
	})

	app.Get("/api/v1/teams", ctrl.List)
	app.Post("/api/v1/teams", ctrl.Create)
	app.Get("/api/v1/teams/:id", ctrl.GetByID)
	app.Put("/api/v1/teams/:id", ctrl.Update)
	app.Delete("/api/v1/teams/:id", ctrl.Delete)
	return app
}

func parseBody(t *testing.T, r io.Reader) map[string]interface{} {
	t.Helper()
	var out map[string]interface{}
	if err := json.NewDecoder(r).Decode(&out); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	return out
}

// ---- List ------------------------------------------------------------

func TestTeamController_List_ReturnsTeams(t *testing.T) {
	id := uuid.New()
	repo := &mockTeamRepo{
		findAllFn: func(_ context.Context, page, pageSize int) ([]*entities.Team, int64, error) {
			return []*entities.Team{{ID: id, Name: "Alpha"}}, 1, nil
		},
	}
	app := newTeamApp(repo)

	resp, err := app.Test(httptest.NewRequest("GET", "/api/v1/teams", nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
	body := parseBody(t, resp.Body)
	if body["success"] != true {
		t.Errorf("expected success=true")
	}
}

func TestTeamController_List_ClampsPageSizeAt100(t *testing.T) {
	var capturedPageSize int
	repo := &mockTeamRepo{
		findAllFn: func(_ context.Context, page, pageSize int) ([]*entities.Team, int64, error) {
			capturedPageSize = pageSize
			return nil, 0, nil
		},
	}
	app := newTeamApp(repo)

	app.Test(httptest.NewRequest("GET", "/api/v1/teams?page_size=999", nil))
	if capturedPageSize != 100 {
		t.Errorf("expected page_size clamped to 100, got %d", capturedPageSize)
	}
}

func TestTeamController_List_DefaultsInvalidPage(t *testing.T) {
	var capturedPage int
	repo := &mockTeamRepo{
		findAllFn: func(_ context.Context, page, pageSize int) ([]*entities.Team, int64, error) {
			capturedPage = page
			return nil, 0, nil
		},
	}
	app := newTeamApp(repo)

	app.Test(httptest.NewRequest("GET", "/api/v1/teams?page=0", nil))
	if capturedPage != 1 {
		t.Errorf("expected page defaulted to 1, got %d", capturedPage)
	}
}

// ---- Create ----------------------------------------------------------

func TestTeamController_Create_Success(t *testing.T) {
	repo := &mockTeamRepo{
		existsByNameFn: func(_ context.Context, _ string, _ *uuid.UUID) (bool, error) { return false, nil },
		createFn:       func(_ context.Context, _ *entities.Team) error { return nil },
	}
	app := newTeamApp(repo)

	body, _ := json.Marshal(map[string]string{"name": "Awesome Team"})
	req := httptest.NewRequest("POST", "/api/v1/teams", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 201 {
		t.Errorf("expected 201, got %d", resp.StatusCode)
	}
}

func TestTeamController_Create_EmptyName_Returns400(t *testing.T) {
	app := newTeamApp(&mockTeamRepo{})

	body, _ := json.Marshal(map[string]string{"name": "   "})
	req := httptest.NewRequest("POST", "/api/v1/teams", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

func TestTeamController_Create_NameTooLong_Returns400(t *testing.T) {
	app := newTeamApp(&mockTeamRepo{})

	longName := make([]byte, 256)
	for i := range longName {
		longName[i] = 'a'
	}
	body, _ := json.Marshal(map[string]string{"name": string(longName)})
	req := httptest.NewRequest("POST", "/api/v1/teams", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

func TestTeamController_Create_DuplicateName_Returns409(t *testing.T) {
	repo := &mockTeamRepo{
		existsByNameFn: func(_ context.Context, _ string, _ *uuid.UUID) (bool, error) { return true, nil },
	}
	app := newTeamApp(repo)

	body, _ := json.Marshal(map[string]string{"name": "Existing Team"})
	req := httptest.NewRequest("POST", "/api/v1/teams", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	if resp.StatusCode != 409 {
		t.Errorf("expected 409, got %d", resp.StatusCode)
	}
}

func TestTeamController_Create_NoUsername_Returns401(t *testing.T) {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	ctrl := controllers.NewTeamController(&mockTeamRepo{})
	// no claims injected
	app.Post("/api/v1/teams", ctrl.Create)

	body, _ := json.Marshal(map[string]string{"name": "Some Team"})
	req := httptest.NewRequest("POST", "/api/v1/teams", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	if resp.StatusCode != 401 {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
}

// ---- GetByID ---------------------------------------------------------

func TestTeamController_GetByID_Success(t *testing.T) {
	id := uuid.New()
	repo := &mockTeamRepo{
		findByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.Team, error) {
			return &entities.Team{ID: id, Name: "Beta"}, nil
		},
	}
	app := newTeamApp(repo)

	resp, err := app.Test(httptest.NewRequest("GET", fmt.Sprintf("/api/v1/teams/%s", id), nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
}

func TestTeamController_GetByID_NotFound_Returns404(t *testing.T) {
	repo := &mockTeamRepo{
		findByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.Team, error) {
			return nil, gorm.ErrRecordNotFound
		},
	}
	app := newTeamApp(repo)

	resp, _ := app.Test(httptest.NewRequest("GET", fmt.Sprintf("/api/v1/teams/%s", uuid.New()), nil))
	if resp.StatusCode != 404 {
		t.Errorf("expected 404, got %d", resp.StatusCode)
	}
}

func TestTeamController_GetByID_InvalidID_Returns400(t *testing.T) {
	app := newTeamApp(&mockTeamRepo{})

	resp, _ := app.Test(httptest.NewRequest("GET", "/api/v1/teams/not-a-uuid", nil))
	if resp.StatusCode != 400 {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

// ---- Update ----------------------------------------------------------

func TestTeamController_Update_Success(t *testing.T) {
	id := uuid.New()
	newName := "Updated Name"
	repo := &mockTeamRepo{
		findByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.Team, error) {
			return &entities.Team{ID: id, Name: "Old Name"}, nil
		},
		existsByNameFn: func(_ context.Context, _ string, _ *uuid.UUID) (bool, error) { return false, nil },
		updateFn:       func(_ context.Context, _ *entities.Team) error { return nil },
	}
	app := newTeamApp(repo)

	body, _ := json.Marshal(map[string]string{"name": newName})
	req := httptest.NewRequest("PUT", fmt.Sprintf("/api/v1/teams/%s", id), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
}

func TestTeamController_Update_NotFound_Returns404(t *testing.T) {
	repo := &mockTeamRepo{
		findByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.Team, error) {
			return nil, gorm.ErrRecordNotFound
		},
	}
	app := newTeamApp(repo)

	body, _ := json.Marshal(map[string]string{"name": "x"})
	req := httptest.NewRequest("PUT", fmt.Sprintf("/api/v1/teams/%s", uuid.New()), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	if resp.StatusCode != 404 {
		t.Errorf("expected 404, got %d", resp.StatusCode)
	}
}

func TestTeamController_Update_DuplicateName_Returns409(t *testing.T) {
	id := uuid.New()
	repo := &mockTeamRepo{
		findByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.Team, error) {
			return &entities.Team{ID: id, Name: "Old Name"}, nil
		},
		existsByNameFn: func(_ context.Context, _ string, _ *uuid.UUID) (bool, error) { return true, nil },
	}
	app := newTeamApp(repo)

	body, _ := json.Marshal(map[string]string{"name": "Taken Name"})
	req := httptest.NewRequest("PUT", fmt.Sprintf("/api/v1/teams/%s", id), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	if resp.StatusCode != 409 {
		t.Errorf("expected 409, got %d", resp.StatusCode)
	}
}

func TestTeamController_Update_EmptyName_Returns400(t *testing.T) {
	id := uuid.New()
	repo := &mockTeamRepo{
		findByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.Team, error) {
			return &entities.Team{ID: id, Name: "Old Name"}, nil
		},
	}
	app := newTeamApp(repo)

	body, _ := json.Marshal(map[string]string{"name": "   "})
	req := httptest.NewRequest("PUT", fmt.Sprintf("/api/v1/teams/%s", id), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

// ---- Delete ----------------------------------------------------------

func TestTeamController_Delete_Success(t *testing.T) {
	id := uuid.New()
	repo := &mockTeamRepo{
		findByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.Team, error) {
			return &entities.Team{ID: id}, nil
		},
		deleteFn: func(_ context.Context, _ uuid.UUID) error { return nil },
	}
	app := newTeamApp(repo)

	resp, err := app.Test(httptest.NewRequest("DELETE", fmt.Sprintf("/api/v1/teams/%s", id), nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
	b := parseBody(t, resp.Body)
	data, _ := b["data"].(map[string]interface{})
	if data["message"] != "team deleted" {
		t.Errorf("unexpected message: %v", data["message"])
	}
}

func TestTeamController_Delete_NotFound_Returns404(t *testing.T) {
	repo := &mockTeamRepo{
		findByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.Team, error) {
			return nil, gorm.ErrRecordNotFound
		},
	}
	app := newTeamApp(repo)

	resp, _ := app.Test(httptest.NewRequest("DELETE", fmt.Sprintf("/api/v1/teams/%s", uuid.New()), nil))
	if resp.StatusCode != 404 {
		t.Errorf("expected 404, got %d", resp.StatusCode)
	}
}
