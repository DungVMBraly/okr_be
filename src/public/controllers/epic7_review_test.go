package controllers_test

// Epic 7: Cycle Review & Closure — Stories 7.1–7.5
// Covers: final notes, KR note, reply thread, cancel objective/KR,
//         final snapshot trigger, final status calculation, un-cancel.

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

// ─── helpers ─────────────────────────────────────────────────────────────────

func newNoteApp(noteRepo *mockFinalNoteRepo, objRepo *mockObjectiveRepo, krRepo *mockKRRepo, cycleRepo *mockCycleRepo) *fiber.App {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	ctrl := controllers.NewFinalNoteController(noteRepo, objRepo, krRepo, cycleRepo)
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("claims", map[string]interface{}{"username": "leader"})
		return c.Next()
	})
	app.Post("/api/v1/objectives/:id/final-notes", ctrl.CreateObjectiveNote)
	app.Post("/api/v1/key-results/:id/final-notes", ctrl.CreateKRNote)
	app.Post("/api/v1/final-notes/:id/replies", ctrl.CreateReply)
	app.Get("/api/v1/objectives/:id/final-notes", ctrl.ListObjectiveNotes)
	app.Get("/api/v1/key-results/:id/final-notes", ctrl.ListKRNotes)
	return app
}

// ─── Story 7.1: Final Notes & Review Thread ───────────────────────────────────

func TestFinalNote_71_CreateObjectiveNote_ReviewingCycle_Success(t *testing.T) {
	cycleID := uuid.New()
	objID := uuid.New()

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
	app := newNoteApp(&mockFinalNoteRepo{}, objRepo, &mockKRRepo{}, cycleRepo)

	body := `{"content":"Great progress this quarter"}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/objectives/%s/final-notes", objID), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 201 {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}
}

func TestFinalNote_71_CreateObjectiveNote_ActiveCycle_Returns409(t *testing.T) {
	cycleID := uuid.New()
	objID := uuid.New()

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
	app := newNoteApp(&mockFinalNoteRepo{}, objRepo, &mockKRRepo{}, cycleRepo)

	body := `{"content":"Note"}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/objectives/%s/final-notes", objID), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 409 {
		t.Fatalf("expected 409 for active cycle, got %d", resp.StatusCode)
	}
}

func TestFinalNote_71_CreateObjectiveNote_EmptyContent_Returns400(t *testing.T) {
	cycleID := uuid.New()
	objID := uuid.New()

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
	app := newNoteApp(&mockFinalNoteRepo{}, objRepo, &mockKRRepo{}, cycleRepo)

	body := `{"content":""}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/objectives/%s/final-notes", objID), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400 for empty content, got %d", resp.StatusCode)
	}
}

func TestFinalNote_71_CreateObjectiveNote_NotFound_Returns404(t *testing.T) {
	objRepo := &mockObjectiveRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.Objective, error) {
			return nil, gorm.ErrRecordNotFound
		},
	}
	app := newNoteApp(&mockFinalNoteRepo{}, objRepo, &mockKRRepo{}, &mockCycleRepo{})

	body := `{"content":"Note"}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/objectives/%s/final-notes", uuid.New()), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 404 {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

func TestFinalNote_71_CreateKRNote_ReviewingCycle_Success(t *testing.T) {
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
	app := newNoteApp(&mockFinalNoteRepo{}, objRepo, krRepo, cycleRepo)

	body := `{"content":"KR note"}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/key-results/%s/final-notes", krID), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 201 {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}
}

func TestFinalNote_71_CreateReply_ReviewingCycle_Success(t *testing.T) {
	cycleID := uuid.New()
	objID := uuid.New()
	parentID := uuid.New()

	noteRepo := &mockFinalNoteRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.FinalNote, error) {
			eID := objID
			return &entities.FinalNote{
				ID:         parentID,
				EntityType: "objective",
				EntityID:   eID,
			}, nil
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
	app := newNoteApp(noteRepo, objRepo, &mockKRRepo{}, cycleRepo)

	body := `{"content":"Acknowledged"}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/final-notes/%s/replies", parentID), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 201 {
		t.Fatalf("expected 201 for reply, got %d", resp.StatusCode)
	}
}

func TestFinalNote_71_ListObjectiveNotes_Success(t *testing.T) {
	objID := uuid.New()
	noteRepo := &mockFinalNoteRepo{
		findByEntityFn: func(ctx context.Context, entityType string, entityID uuid.UUID) ([]*entities.FinalNote, error) {
			return []*entities.FinalNote{
				{ID: uuid.New(), EntityType: "objective", EntityID: entityID, Content: "Good work"},
			}, nil
		},
	}
	app := newNoteApp(noteRepo, &mockObjectiveRepo{}, &mockKRRepo{}, &mockCycleRepo{})
	resp, _ := app.Test(httptest.NewRequest("GET", fmt.Sprintf("/api/v1/objectives/%s/final-notes", objID), nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestFinalNote_71_ListObjectiveNotes_EmptyResult(t *testing.T) {
	objID := uuid.New()
	app := newNoteApp(&mockFinalNoteRepo{}, &mockObjectiveRepo{}, &mockKRRepo{}, &mockCycleRepo{})
	resp, _ := app.Test(httptest.NewRequest("GET", fmt.Sprintf("/api/v1/objectives/%s/final-notes", objID), nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200 for empty notes, got %d", resp.StatusCode)
	}
}

// ─── Story 7.2: Mark Objective/KR Cancelled ───────────────────────────────────
// Cancel is handled by ObjectiveController.CancelObjective — tested in rbac_integration_test.go.
// Additional coverage here for business-logic boundary (must be reviewing cycle).

func TestObjectiveCancel_72_ClosedCycle_Returns409(t *testing.T) {
	cycleID := uuid.New()
	objID := uuid.New()
	objRepo := &mockObjectiveRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.Objective, error) {
			return &entities.Objective{ID: objID, CycleID: cycleID, Status: "active"}, nil
		},
	}
	cycleRepo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: cycleID, Status: "closed"}, nil
		},
	}
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	ctrl := controllers.NewObjectiveController(objRepo, cycleRepo, &mockTeamRepo{})
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("claims", map[string]interface{}{"username": "admin", "role_global": []interface{}{"admin-sso"}})
		return c.Next()
	})
	app.Post("/api/v1/objectives/:id/cancel", ctrl.CancelObjective)

	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/objectives/%s/cancel", objID),
		bytes.NewBufferString(`{"reason":"No longer needed"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 409 {
		t.Fatalf("expected 409 for closed cycle, got %d", resp.StatusCode)
	}
}

func TestObjectiveCancel_72_ReviewingCycle_Success(t *testing.T) {
	cycleID := uuid.New()
	objID := uuid.New()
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
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	ctrl := controllers.NewObjectiveController(objRepo, cycleRepo, &mockTeamRepo{})
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("claims", map[string]interface{}{"username": "admin", "role_global": []interface{}{"admin-sso"}})
		return c.Next()
	})
	app.Post("/api/v1/objectives/:id/cancel", ctrl.CancelObjective)

	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/objectives/%s/cancel", objID),
		bytes.NewBufferString(`{"reason":"Pivoting strategy"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200 for reviewing cycle cancel, got %d", resp.StatusCode)
	}
}

func TestObjectiveCancel_72_NoReason_Returns400(t *testing.T) {
	cycleID := uuid.New()
	objID := uuid.New()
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
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	ctrl := controllers.NewObjectiveController(objRepo, cycleRepo, &mockTeamRepo{})
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("claims", map[string]interface{}{"username": "admin", "role_global": []interface{}{"admin-sso"}})
		return c.Next()
	})
	app.Post("/api/v1/objectives/:id/cancel", ctrl.CancelObjective)

	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/objectives/%s/cancel", objID),
		bytes.NewBufferString(`{}`))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400 for missing reason, got %d", resp.StatusCode)
	}
}
