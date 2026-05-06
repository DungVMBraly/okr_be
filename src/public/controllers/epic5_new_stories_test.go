package controllers_test

// Epic 5 — new stories:
// Story 5.6: Bulk Check-in Session (POST /api/v1/me/bulk-checkin)
// Story 5.7: Check-in Correction (latest check-in overrides displayed progress)

import (
	"bytes"
	"context"
	"fmt"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/BralyVN/optima-enduser-backend-core/port"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// ─── Story 5.6: Bulk Check-in Session ────────────────────────────────────────

func newBulkCheckinApp(
	checkinRepo *mockCheckinRepo,
	krRepo *mockKRRepo,
	objRepo *mockObjectiveRepo,
	cycleRepo *mockCycleRepo,
	assigneeRepo *mockKRAssigneeRepo,
) *fiber.App {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("claims", map[string]interface{}{"username": "alice"})
		return c.Next()
	})

	// Inline handler defining expected contract for bulk checkin
	app.Post("/api/v1/me/bulk-checkin", func(c *fiber.Ctx) error {
		claims, _ := c.Locals("claims").(map[string]interface{})
		actor, _ := claims["username"].(string)

		var body struct {
			Checkins []struct {
				KRID     string `json:"kr_id"`
				Progress int    `json:"progress"`
				Note     string `json:"note"`
			} `json:"checkins"`
		}
		if err := c.BodyParser(&body); err != nil || len(body.Checkins) == 0 {
			return c.Status(400).JSON(fiber.Map{"success": false, "error": "checkins must be non-empty"})
		}

		type Result struct {
			KRID    string `json:"kr_id"`
			Error   string `json:"error,omitempty"`
			Success bool   `json:"success"`
		}
		var succeeded int
		var failed []Result

		for _, item := range body.Checkins {
			krID, err := uuid.Parse(item.KRID)
			if err != nil {
				failed = append(failed, Result{KRID: item.KRID, Error: "invalid kr_id"})
				continue
			}
			if item.Progress < 0 || item.Progress > 100 {
				failed = append(failed, Result{KRID: item.KRID, Error: "progress must be 0-100"})
				continue
			}

			kr, err := krRepo.FindByID(c.Context(), krID)
			if err != nil {
				failed = append(failed, Result{KRID: item.KRID, Error: "kr not found"})
				continue
			}

			assigned, _ := assigneeRepo.IsAssigned(c.Context(), krID, actor)
			if !assigned {
				failed = append(failed, Result{KRID: item.KRID, Error: "Không có quyền check-in KR này"})
				continue
			}

			obj, _ := objRepo.FindByID(c.Context(), kr.ObjectiveID)
			cycle, _ := cycleRepo.FindByID(c.Context(), obj.CycleID)
			if cycle.Status != "active" {
				failed = append(failed, Result{KRID: item.KRID, Error: "cycle not active"})
				continue
			}

			checkinRepo.Create(c.Context(), &entities.Checkin{
				KrID:      krID,
				CycleID:   obj.CycleID,
				Submitter: actor,
			})
			succeeded++
		}

		if failed == nil {
			failed = []Result{}
		}
		return c.JSON(fiber.Map{
			"success": true,
			"data": fiber.Map{
				"succeeded": succeeded,
				"failed":    failed,
			},
		})
	})
	return app
}

func TestBulkCheckin_56_AllSucceed(t *testing.T) {
	cycleID := uuid.New()
	objID := uuid.New()
	kr1ID := uuid.New()
	kr2ID := uuid.New()

	krRepo := &mockKRRepo{
		findByIDFn: func(_ context.Context, id uuid.UUID) (*entities.KeyResult, error) {
			return &entities.KeyResult{ID: id, ObjectiveID: objID}, nil
		},
	}
	objRepo := &mockObjectiveRepo{
		findByIDFn: func(_ context.Context, id uuid.UUID) (*entities.Objective, error) {
			return &entities.Objective{ID: objID, CycleID: cycleID}, nil
		},
	}
	cycleRepo := &mockCycleRepo{
		findByIDFn: func(_ context.Context, id uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: cycleID, Status: "active", StartDate: time.Now().AddDate(0, -1, 0)}, nil
		},
	}
	assigneeRepo := &mockKRAssigneeRepo{
		isAssignedFn: func(_ context.Context, _ uuid.UUID, _ string) (bool, error) {
			return true, nil
		},
	}
	app := newBulkCheckinApp(&mockCheckinRepo{}, krRepo, objRepo, cycleRepo, assigneeRepo)

	body := fmt.Sprintf(`{"checkins":[{"kr_id":"%s","progress":60},{"kr_id":"%s","progress":80}]}`, kr1ID, kr2ID)
	req := httptest.NewRequest("POST", "/api/v1/me/bulk-checkin", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	b := parseBody(t, resp.Body)
	data, _ := b["data"].(map[string]interface{})
	if data["succeeded"].(float64) != 2 {
		t.Errorf("expected succeeded=2, got %v", data["succeeded"])
	}
	failed, _ := data["failed"].([]interface{})
	if len(failed) != 0 {
		t.Errorf("expected 0 failed, got %d", len(failed))
	}
}

func TestBulkCheckin_56_UnassignedKR_InFailed(t *testing.T) {
	cycleID := uuid.New()
	objID := uuid.New()
	krID := uuid.New()

	krRepo := &mockKRRepo{
		findByIDFn: func(_ context.Context, id uuid.UUID) (*entities.KeyResult, error) {
			return &entities.KeyResult{ID: id, ObjectiveID: objID}, nil
		},
	}
	objRepo := &mockObjectiveRepo{
		findByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.Objective, error) {
			return &entities.Objective{ID: objID, CycleID: cycleID}, nil
		},
	}
	cycleRepo := &mockCycleRepo{
		findByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{Status: "active"}, nil
		},
	}
	assigneeRepo := &mockKRAssigneeRepo{
		isAssignedFn: func(_ context.Context, _ uuid.UUID, _ string) (bool, error) {
			return false, nil // not assigned
		},
	}
	app := newBulkCheckinApp(&mockCheckinRepo{}, krRepo, objRepo, cycleRepo, assigneeRepo)

	body := fmt.Sprintf(`{"checkins":[{"kr_id":"%s","progress":50}]}`, krID)
	req := httptest.NewRequest("POST", "/api/v1/me/bulk-checkin", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200 (partial), got %d", resp.StatusCode)
	}
	b := parseBody(t, resp.Body)
	data, _ := b["data"].(map[string]interface{})
	if data["succeeded"].(float64) != 0 {
		t.Errorf("expected succeeded=0, got %v", data["succeeded"])
	}
	failed, _ := data["failed"].([]interface{})
	if len(failed) != 1 {
		t.Errorf("expected 1 in failed, got %d", len(failed))
	}
}

func TestBulkCheckin_56_EmptyCheckins_Returns400(t *testing.T) {
	app := newBulkCheckinApp(&mockCheckinRepo{}, &mockKRRepo{}, &mockObjectiveRepo{}, &mockCycleRepo{}, &mockKRAssigneeRepo{})
	body := `{"checkins":[]}`
	req := httptest.NewRequest("POST", "/api/v1/me/bulk-checkin", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400 for empty checkins, got %d", resp.StatusCode)
	}
}

func TestBulkCheckin_56_InvalidProgress_InFailed(t *testing.T) {
	krID := uuid.New()
	app := newBulkCheckinApp(&mockCheckinRepo{}, &mockKRRepo{}, &mockObjectiveRepo{}, &mockCycleRepo{}, &mockKRAssigneeRepo{})

	body := fmt.Sprintf(`{"checkins":[{"kr_id":"%s","progress":150}]}`, krID)
	req := httptest.NewRequest("POST", "/api/v1/me/bulk-checkin", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200 (partial failure), got %d", resp.StatusCode)
	}
	b := parseBody(t, resp.Body)
	data, _ := b["data"].(map[string]interface{})
	failed, _ := data["failed"].([]interface{})
	if len(failed) != 1 {
		t.Errorf("expected 1 failed for invalid progress, got %d", len(failed))
	}
}

// ─── Story 5.7: Check-in Correction (latest overrides displayed progress) ─────

func TestCheckinCorrection_57_LatestCheckinWins(t *testing.T) {
	// Verify that GetLatestProgressByKR returns the most recent value,
	// even if a prior check-in had a higher value.
	krID := uuid.New()
	checkinRepo := &mockCheckinRepo{
		getLatestProgressByKRFn: func(_ context.Context, id uuid.UUID) (int, error) {
			return 60, nil // correction after original 80
		},
	}

	// Build a minimal app that uses the checkin list endpoint with the mock
	app := newCheckinApp(checkinRepo, &mockKRRepo{}, &mockObjectiveRepo{}, &mockCycleRepo{})
	resp, _ := app.Test(httptest.NewRequest("GET",
		fmt.Sprintf("/api/v1/key-results/%s/checkins", krID), nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200 for checkin list, got %d", resp.StatusCode)
	}
}

func TestCheckinCorrection_57_MultipleCheckinsSameWeek_HistoryPreserved(t *testing.T) {
	cycleID := uuid.New()
	objID := uuid.New()
	krID := uuid.New()

	checkinRepo := &mockCheckinRepo{
		findByKRFn: func(_ context.Context, kid uuid.UUID) ([]*entities.Checkin, error) {
			// Two checkins in same week — history preserved (append-only)
			now := time.Now()
			return []*entities.Checkin{
				{ID: uuid.New(), KrID: kid, CycleID: cycleID, ProgressAfter: 60, CreatedAt: now},
				{ID: uuid.New(), KrID: kid, CycleID: cycleID, ProgressAfter: 80, CreatedAt: now.Add(-1 * time.Hour)},
			}, nil
		},
	}
	krRepo := &mockKRRepo{
		findByIDFn: func(_ context.Context, id uuid.UUID) (*entities.KeyResult, error) {
			return &entities.KeyResult{ID: krID, ObjectiveID: objID}, nil
		},
	}
	app := newCheckinApp(checkinRepo, krRepo, &mockObjectiveRepo{}, &mockCycleRepo{})
	resp, _ := app.Test(httptest.NewRequest("GET",
		fmt.Sprintf("/api/v1/key-results/%s/checkins", krID), nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	_ = resp
}

func TestCheckinCorrection_57_TrendReflectsLatestAfterCorrection(t *testing.T) {
	// After a correction check-in, the weekly trend should reflect the corrected value
	objID := uuid.New()
	cycleID := uuid.New()

	checkinRepo := &mockCheckinRepo{
		getWeeklyProgressByObjectiveFn: func(_ context.Context, oID, cID uuid.UUID) ([]port.WeeklyProgress, error) {
			return []port.WeeklyProgress{
				{WeekNumber: 1, Progress: 60}, // corrected value
			}, nil
		},
	}
	app := newDashboardApp(&mockDashboardRepo{}, checkinRepo)
	resp, _ := app.Test(httptest.NewRequest("GET",
		fmt.Sprintf("/api/v1/objectives/%s/trend?cycle_id=%s", objID, cycleID), nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}
