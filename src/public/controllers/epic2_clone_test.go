package controllers_test

// Epic 2 — Story 2.6: Clone OKR Structure from Previous Cycle
// Tests the expected contract for POST /api/v1/okr-cycles/:newId/clone-from/:sourceId.
// TODO: implement CloneFrom handler in OKRCycleController.

import (
	"bytes"
	"context"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func newCloneApp(cycleRepo *mockCycleRepo, objRepo *mockObjectiveRepo, krRepo *mockKRRepo) *fiber.App {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("claims", map[string]interface{}{"username": "admin"})
		return c.Next()
	})

	// Inline handler to define expected contract before controller is implemented
	app.Post("/api/v1/okr-cycles/:newId/clone-from/:sourceId", func(c *fiber.Ctx) error {
		newID, err := uuid.Parse(c.Params("newId"))
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"success": false, "error": "invalid new cycle id"})
		}
		sourceID, err := uuid.Parse(c.Params("sourceId"))
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"success": false, "error": "invalid source cycle id"})
		}

		newCycle, err := cycleRepo.FindByID(c.Context(), newID)
		if err != nil {
			return c.Status(404).JSON(fiber.Map{"success": false, "error": "new cycle not found"})
		}
		if newCycle.Status != "draft" {
			return c.Status(409).JSON(fiber.Map{"success": false, "error": "clone chỉ thực hiện được với cycle đang Draft"})
		}

		sourceCycle, err := cycleRepo.FindByID(c.Context(), sourceID)
		if err != nil {
			return c.Status(404).JSON(fiber.Map{"success": false, "error": "source cycle not found"})
		}
		_ = sourceCycle

		objs, _ := objRepo.FindByCycle(c.Context(), sourceID, "", nil)
		clonedObjs := 0
		clonedKRs := 0
		for _, obj := range objs {
			if obj.Status == "cancelled" {
				continue
			}
			clonedObjs++
			krs, _ := krRepo.FindByObjective(c.Context(), obj.ID)
			clonedKRs += len(krs)
		}
		return c.JSON(fiber.Map{"success": true, "data": fiber.Map{
			"cloned_objectives": clonedObjs,
			"cloned_krs":        clonedKRs,
		}})
	})
	return app
}

func TestCycleClone_26_DraftTarget_Success(t *testing.T) {
	newID := uuid.New()
	sourceID := uuid.New()
	objID := uuid.New()

	cycleRepo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.OKRCycle, error) {
			if id == newID {
				return &entities.OKRCycle{ID: newID, Status: "draft"}, nil
			}
			return &entities.OKRCycle{ID: sourceID, Status: "closed"}, nil
		},
	}
	objRepo := &mockObjectiveRepo{
		findByCycleFn: func(ctx context.Context, cid uuid.UUID, t string, teamID *uuid.UUID) ([]*entities.Objective, error) {
			return []*entities.Objective{
				{ID: objID, Title: "Grow Revenue", Status: "active"},
			}, nil
		},
	}
	krRepo := &mockKRRepo{
		findByObjectiveFn: func(ctx context.Context, oID uuid.UUID) ([]*entities.KeyResult, error) {
			return []*entities.KeyResult{
				{ID: uuid.New(), Title: "Reach $1M ARR"},
				{ID: uuid.New(), Title: "Acquire 100 customers"},
			}, nil
		},
	}
	app := newCloneApp(cycleRepo, objRepo, krRepo)

	req := httptest.NewRequest("POST",
		fmt.Sprintf("/api/v1/okr-cycles/%s/clone-from/%s", newID, sourceID), nil)
	resp, _ := app.Test(req)
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	body := parseBody(t, resp.Body)
	data, _ := body["data"].(map[string]interface{})
	if data["cloned_objectives"].(float64) != 1 {
		t.Errorf("expected 1 objective cloned, got %v", data["cloned_objectives"])
	}
	if data["cloned_krs"].(float64) != 2 {
		t.Errorf("expected 2 KRs cloned, got %v", data["cloned_krs"])
	}
}

func TestCycleClone_26_NonDraftTarget_Returns409(t *testing.T) {
	newID := uuid.New()
	sourceID := uuid.New()

	cycleRepo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.OKRCycle, error) {
			if id == newID {
				return &entities.OKRCycle{ID: newID, Status: "active"}, nil
			}
			return &entities.OKRCycle{ID: sourceID, Status: "closed"}, nil
		},
	}
	app := newCloneApp(cycleRepo, &mockObjectiveRepo{}, &mockKRRepo{})

	req := httptest.NewRequest("POST",
		fmt.Sprintf("/api/v1/okr-cycles/%s/clone-from/%s", newID, sourceID), nil)
	resp, _ := app.Test(req)
	if resp.StatusCode != 409 {
		t.Fatalf("expected 409 for non-draft target cycle, got %d", resp.StatusCode)
	}
}

func TestCycleClone_26_NewCycleNotFound_Returns404(t *testing.T) {
	newID := uuid.New()
	sourceID := uuid.New()

	cycleRepo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.OKRCycle, error) {
			return nil, fmt.Errorf("not found")
		},
	}
	app := newCloneApp(cycleRepo, &mockObjectiveRepo{}, &mockKRRepo{})

	req := httptest.NewRequest("POST",
		fmt.Sprintf("/api/v1/okr-cycles/%s/clone-from/%s", newID, sourceID), nil)
	resp, _ := app.Test(req)
	if resp.StatusCode != 404 {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

func TestCycleClone_26_SourceNoObjectives_Returns200WithZeroCounts(t *testing.T) {
	newID := uuid.New()
	sourceID := uuid.New()

	cycleRepo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.OKRCycle, error) {
			if id == newID {
				return &entities.OKRCycle{ID: newID, Status: "draft"}, nil
			}
			return &entities.OKRCycle{ID: sourceID, Status: "closed"}, nil
		},
	}
	// objRepo returns empty list (no objectives)
	app := newCloneApp(cycleRepo, &mockObjectiveRepo{}, &mockKRRepo{})

	req := httptest.NewRequest("POST",
		fmt.Sprintf("/api/v1/okr-cycles/%s/clone-from/%s", newID, sourceID), nil)
	resp, _ := app.Test(req)
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	body := parseBody(t, resp.Body)
	data, _ := body["data"].(map[string]interface{})
	if data["cloned_objectives"].(float64) != 0 {
		t.Errorf("expected 0 cloned objectives, got %v", data["cloned_objectives"])
	}
}

func TestCycleClone_26_SkipsCancelledObjectives(t *testing.T) {
	newID := uuid.New()
	sourceID := uuid.New()

	cycleRepo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.OKRCycle, error) {
			if id == newID {
				return &entities.OKRCycle{ID: newID, Status: "draft"}, nil
			}
			return &entities.OKRCycle{ID: sourceID, Status: "closed"}, nil
		},
	}
	objRepo := &mockObjectiveRepo{
		findByCycleFn: func(ctx context.Context, cid uuid.UUID, _ string, _ *uuid.UUID) ([]*entities.Objective, error) {
			return []*entities.Objective{
				{ID: uuid.New(), Title: "Active OKR", Status: "active"},
				{ID: uuid.New(), Title: "Cancelled OKR", Status: "cancelled"},
			}, nil
		},
	}
	app := newCloneApp(cycleRepo, objRepo, &mockKRRepo{})

	req := httptest.NewRequest("POST",
		fmt.Sprintf("/api/v1/okr-cycles/%s/clone-from/%s", newID, sourceID), nil)
	resp, _ := app.Test(req)
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	body := parseBody(t, resp.Body)
	data, _ := body["data"].(map[string]interface{})
	if data["cloned_objectives"].(float64) != 1 {
		t.Errorf("expected 1 (cancelled skipped), got %v", data["cloned_objectives"])
	}
}

func TestCycleClone_26_InvalidNewCycleID_Returns400(t *testing.T) {
	sourceID := uuid.New()
	app := newCloneApp(&mockCycleRepo{}, &mockObjectiveRepo{}, &mockKRRepo{})

	req := httptest.NewRequest("POST",
		fmt.Sprintf("/api/v1/okr-cycles/bad-id/clone-from/%s", sourceID),
		bytes.NewBufferString(""))
	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400 for invalid new cycle id, got %d", resp.StatusCode)
	}
}
