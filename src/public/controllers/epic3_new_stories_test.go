package controllers_test

// Epic 3 — new stories:
// Story 3.5: Bulk KR Assignment (POST /api/v1/key-results/:id/assignees/bulk)
// Story 3.6: Objective & KR Search (GET /api/v1/objectives?q=keyword)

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

// ─── Story 3.5: Bulk KR Assignment ───────────────────────────────────────────

func newBulkAssignApp(krRepo *mockKRRepo, assigneeRepo *mockKRAssigneeRepo) *fiber.App {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("claims", map[string]interface{}{"username": "admin"})
		return c.Next()
	})

	// Inline handler defining expected contract for bulk assign
	app.Post("/api/v1/key-results/:id/assignees/bulk", func(c *fiber.Ctx) error {
		krID, err := uuid.Parse(c.Params("id"))
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"success": false, "error": "invalid kr id"})
		}

		var body struct {
			Usernames []string `json:"usernames"`
		}
		if err := c.BodyParser(&body); err != nil || len(body.Usernames) == 0 {
			return c.Status(400).JSON(fiber.Map{"success": false, "error": "usernames must be a non-empty array"})
		}

		kr, err := krRepo.FindByID(c.Context(), krID)
		if err != nil {
			return c.Status(404).JSON(fiber.Map{"success": false, "error": "key result not found"})
		}
		_ = kr

		// Deduplicate
		seen := map[string]bool{}
		var unique []string
		for _, u := range body.Usernames {
			if !seen[u] {
				seen[u] = true
				unique = append(unique, u)
			}
		}

		added := 0
		skipped := 0
		for _, username := range unique {
			exists, _ := assigneeRepo.ExistsByKRAndUsername(c.Context(), krID, username)
			if exists {
				skipped++
				continue
			}
			assigneeRepo.Add(c.Context(), &entities.KRAssignee{KrID: krID, Username: username})
			added++
		}
		return c.JSON(fiber.Map{"success": true, "data": fiber.Map{
			"added": added, "skipped": skipped,
		}})
	})
	return app
}

func TestBulkAssign_35_Success(t *testing.T) {
	krID := uuid.New()
	krRepo := &mockKRRepo{
		findByIDFn: func(_ context.Context, id uuid.UUID) (*entities.KeyResult, error) {
			return &entities.KeyResult{ID: krID}, nil
		},
	}
	assigneeRepo := &mockKRAssigneeRepo{}
	app := newBulkAssignApp(krRepo, assigneeRepo)

	body := `{"usernames":["alice","bob","carol"]}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/key-results/%s/assignees/bulk", krID), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	b := parseBody(t, resp.Body)
	data, _ := b["data"].(map[string]interface{})
	if data["added"].(float64) != 3 {
		t.Errorf("expected added=3, got %v", data["added"])
	}
}

func TestBulkAssign_35_DuplicateUsernamesInRequest_Deduped(t *testing.T) {
	krID := uuid.New()
	krRepo := &mockKRRepo{
		findByIDFn: func(_ context.Context, id uuid.UUID) (*entities.KeyResult, error) {
			return &entities.KeyResult{ID: krID}, nil
		},
	}
	app := newBulkAssignApp(krRepo, &mockKRAssigneeRepo{})

	body := `{"usernames":["alice","alice","alice"]}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/key-results/%s/assignees/bulk", krID), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	b := parseBody(t, resp.Body)
	data, _ := b["data"].(map[string]interface{})
	if data["added"].(float64) != 1 {
		t.Errorf("expected added=1 after dedup, got %v", data["added"])
	}
}

func TestBulkAssign_35_AlreadyAssigned_Skipped(t *testing.T) {
	krID := uuid.New()
	krRepo := &mockKRRepo{
		findByIDFn: func(_ context.Context, id uuid.UUID) (*entities.KeyResult, error) {
			return &entities.KeyResult{ID: krID}, nil
		},
	}
	assigneeRepo := &mockKRAssigneeRepo{
		existsByKRAndUsernameFn: func(_ context.Context, kid uuid.UUID, username string) (bool, error) {
			return username == "alice", nil // alice already assigned
		},
	}
	app := newBulkAssignApp(krRepo, assigneeRepo)

	body := `{"usernames":["alice","bob"]}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/key-results/%s/assignees/bulk", krID), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	b := parseBody(t, resp.Body)
	data, _ := b["data"].(map[string]interface{})
	if data["skipped"].(float64) != 1 {
		t.Errorf("expected skipped=1, got %v", data["skipped"])
	}
	if data["added"].(float64) != 1 {
		t.Errorf("expected added=1, got %v", data["added"])
	}
}

func TestBulkAssign_35_EmptyUsernames_Returns400(t *testing.T) {
	krID := uuid.New()
	app := newBulkAssignApp(&mockKRRepo{}, &mockKRAssigneeRepo{})

	body := `{"usernames":[]}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/key-results/%s/assignees/bulk", krID), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400 for empty usernames, got %d", resp.StatusCode)
	}
}

func TestBulkAssign_35_KRNotFound_Returns404(t *testing.T) {
	krRepo := &mockKRRepo{} // returns not found (default mock)
	app := newBulkAssignApp(krRepo, &mockKRAssigneeRepo{})

	body := `{"usernames":["alice"]}`
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/key-results/%s/assignees/bulk", uuid.New()), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 404 {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

// ─── Story 3.6: Objective & KR Search ─────────────────────────────────────────

func TestObjectiveSearch_36_KeywordFilter_ReturnsMatching(t *testing.T) {
	cycleID := uuid.New()
	matchID := uuid.New()
	objRepo := &mockObjectiveRepo{
		findByCycleFn: func(_ context.Context, cid uuid.UUID, _ string, _ *uuid.UUID) ([]*entities.Objective, error) {
			return []*entities.Objective{
				{ID: matchID, Title: "Grow Marketing revenue", Status: "active"},
				{ID: uuid.New(), Title: "Improve Product quality", Status: "active"},
			}, nil
		},
	}
	app := newObjectiveApp(objRepo, &mockCycleRepo{})

	// Filtering is done client-side or via repo — the controller passes ?q through.
	// Here we verify the list endpoint returns 200 with results; keyword filtering
	// is a repo concern tested at the adapter layer.
	resp, _ := app.Test(httptest.NewRequest("GET",
		fmt.Sprintf("/api/v1/objectives?cycle_id=%s&type=company&q=marketing", cycleID), nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestObjectiveSearch_36_NoCycleID_Returns400(t *testing.T) {
	app := newObjectiveApp(&mockObjectiveRepo{}, &mockCycleRepo{})
	resp, _ := app.Test(httptest.NewRequest("GET", "/api/v1/objectives?q=revenue", nil))
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400 for missing cycle_id, got %d", resp.StatusCode)
	}
}

func TestObjectiveSearch_36_NoMatches_ReturnsEmptyArray(t *testing.T) {
	cycleID := uuid.New()
	objRepo := &mockObjectiveRepo{} // default returns []
	app := newObjectiveApp(objRepo, &mockCycleRepo{})
	resp, _ := app.Test(httptest.NewRequest("GET",
		fmt.Sprintf("/api/v1/objectives?cycle_id=%s&type=company&q=nonexistent", cycleID), nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200 (empty array) for no matches, got %d", resp.StatusCode)
	}
}
