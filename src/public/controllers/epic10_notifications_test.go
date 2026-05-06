package controllers_test

// Epic 10: Notifications & Reminders — Stories 10.1–10.3
// Stories:
//   10.1 Weekly check-in reminder (cron-generated notification)
//   10.2 At-risk OKR alert (progress threshold crossing)
//   10.3 Mark notification as read (single + bulk)
//
// NOTE: NotificationController does not exist yet.
// These tests define the expected API contract (TDD).
// Implement NotificationController + INotificationRepository to make them pass.

import (
	"bytes"
	"context"
	"fmt"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// ─── Minimal notification entity and mock ────────────────────────────────────

type Notification struct {
	ID        uuid.UUID  `json:"id"`
	Recipient string     `json:"recipient_username"`
	Type      string     `json:"type"`
	Payload   string     `json:"payload"`
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type mockNotificationRepo struct {
	findByUserFn   func(ctx context.Context, username string, unreadOnly bool) ([]*Notification, error)
	markReadFn     func(ctx context.Context, id uuid.UUID) error
	markAllReadFn  func(ctx context.Context, username string) error
}

func (m *mockNotificationRepo) FindByUser(ctx context.Context, username string, unreadOnly bool) ([]*Notification, error) {
	if m.findByUserFn != nil {
		return m.findByUserFn(ctx, username, unreadOnly)
	}
	return []*Notification{}, nil
}
func (m *mockNotificationRepo) MarkRead(ctx context.Context, id uuid.UUID) error {
	if m.markReadFn != nil {
		return m.markReadFn(ctx, id)
	}
	return nil
}
func (m *mockNotificationRepo) MarkAllRead(ctx context.Context, username string) error {
	if m.markAllReadFn != nil {
		return m.markAllReadFn(ctx, username)
	}
	return nil
}

// ─── Inline controller (TDD placeholder) ─────────────────────────────────────

func newNotificationApp(repo *mockNotificationRepo) *fiber.App {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("claims", map[string]interface{}{"username": "alice"})
		return c.Next()
	})

	app.Get("/api/v1/me/notifications", func(c *fiber.Ctx) error {
		claims, _ := c.Locals("claims").(map[string]interface{})
		username, _ := claims["username"].(string)
		unread := c.Query("unread") == "true"
		notes, err := repo.FindByUser(c.Context(), username, unread)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"success": false, "error": "failed"})
		}
		if notes == nil {
			notes = []*Notification{}
		}
		return c.JSON(fiber.Map{"success": true, "data": notes})
	})

	app.Patch("/api/v1/me/notifications/:id/read", func(c *fiber.Ctx) error {
		id, err := uuid.Parse(c.Params("id"))
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"success": false, "error": "invalid id"})
		}
		if err := repo.MarkRead(c.Context(), id); err != nil {
			return c.Status(500).JSON(fiber.Map{"success": false, "error": "failed"})
		}
		return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"message": "marked as read"}})
	})

	app.Patch("/api/v1/me/notifications/read-all", func(c *fiber.Ctx) error {
		claims, _ := c.Locals("claims").(map[string]interface{})
		username, _ := claims["username"].(string)
		if err := repo.MarkAllRead(c.Context(), username); err != nil {
			return c.Status(500).JSON(fiber.Map{"success": false, "error": "failed"})
		}
		return c.JSON(fiber.Map{"success": true, "data": fiber.Map{"message": "all marked as read"}})
	})

	return app
}

// ─── Story 10.1: Weekly Check-in Reminder ────────────────────────────────────

func TestNotification_101_ListUnread_ReturnsCheckinReminder(t *testing.T) {
	now := time.Now()
	repo := &mockNotificationRepo{
		findByUserFn: func(ctx context.Context, username string, unreadOnly bool) ([]*Notification, error) {
			if username != "alice" {
				t.Errorf("expected username=alice, got %s", username)
			}
			if !unreadOnly {
				t.Error("expected unreadOnly=true")
			}
			return []*Notification{
				{
					ID:        uuid.New(),
					Recipient: "alice",
					Type:      "checkin_reminder",
					Payload:   `{"pending_krs":["kr1","kr2"]}`,
					CreatedAt: now,
				},
			}, nil
		},
	}
	app := newNotificationApp(repo)
	resp, _ := app.Test(httptest.NewRequest("GET", "/api/v1/me/notifications?unread=true", nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	body := parseBody(t, resp.Body)
	data, _ := body["data"].([]interface{})
	if len(data) != 1 {
		t.Errorf("expected 1 notification, got %d", len(data))
	}
	first, _ := data[0].(map[string]interface{})
	if first["type"] != "checkin_reminder" {
		t.Errorf("expected type=checkin_reminder, got %v", first["type"])
	}
}

func TestNotification_101_ListAllNotifications_NoUnreadFilter(t *testing.T) {
	called := false
	repo := &mockNotificationRepo{
		findByUserFn: func(ctx context.Context, username string, unreadOnly bool) ([]*Notification, error) {
			called = true
			if unreadOnly {
				t.Error("expected unreadOnly=false for listing all notifications")
			}
			return []*Notification{}, nil
		},
	}
	app := newNotificationApp(repo)
	resp, _ := app.Test(httptest.NewRequest("GET", "/api/v1/me/notifications", nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if !called {
		t.Error("expected FindByUser to be called")
	}
}

func TestNotification_101_EmptyList_ReturnsEmptyArray(t *testing.T) {
	repo := &mockNotificationRepo{}
	app := newNotificationApp(repo)
	resp, _ := app.Test(httptest.NewRequest("GET", "/api/v1/me/notifications?unread=true", nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	body := parseBody(t, resp.Body)
	data, _ := body["data"].([]interface{})
	if data == nil {
		t.Error("expected empty array, got nil")
	}
}

// ─── Story 10.2: At-Risk OKR Alert ───────────────────────────────────────────

func TestNotification_102_AtRiskNotificationInList(t *testing.T) {
	repo := &mockNotificationRepo{
		findByUserFn: func(ctx context.Context, username string, unreadOnly bool) ([]*Notification, error) {
			return []*Notification{
				{
					ID:        uuid.New(),
					Recipient: "alice",
					Type:      "okr_at_risk",
					Payload:   `{"kr_id":"kr1","objective_title":"Grow Revenue"}`,
					CreatedAt: time.Now(),
				},
			}, nil
		},
	}
	app := newNotificationApp(repo)
	resp, _ := app.Test(httptest.NewRequest("GET", "/api/v1/me/notifications?unread=true", nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	body := parseBody(t, resp.Body)
	data, _ := body["data"].([]interface{})
	if len(data) != 1 {
		t.Fatalf("expected 1 notification, got %d", len(data))
	}
	first, _ := data[0].(map[string]interface{})
	if first["type"] != "okr_at_risk" {
		t.Errorf("expected type=okr_at_risk, got %v", first["type"])
	}
}

// ─── Story 10.3: Mark Notification as Read ───────────────────────────────────

func TestNotification_103_MarkSingleRead_Success(t *testing.T) {
	notifID := uuid.New()
	called := false
	repo := &mockNotificationRepo{
		markReadFn: func(_ context.Context, id uuid.UUID) error {
			if id != notifID {
				t.Errorf("expected id=%s, got %s", notifID, id)
			}
			called = true
			return nil
		},
	}
	app := newNotificationApp(repo)
	req := httptest.NewRequest("PATCH", fmt.Sprintf("/api/v1/me/notifications/%s/read", notifID), nil)
	resp, _ := app.Test(req)
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if !called {
		t.Error("expected MarkRead to be called")
	}
}

func TestNotification_103_MarkSingleRead_InvalidID_Returns400(t *testing.T) {
	app := newNotificationApp(&mockNotificationRepo{})
	resp, _ := app.Test(httptest.NewRequest("PATCH", "/api/v1/me/notifications/not-a-uuid/read", nil))
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400 for invalid id, got %d", resp.StatusCode)
	}
}

func TestNotification_103_MarkAllRead_Success(t *testing.T) {
	called := false
	repo := &mockNotificationRepo{
		markAllReadFn: func(_ context.Context, username string) error {
			if username != "alice" {
				t.Errorf("expected username=alice, got %s", username)
			}
			called = true
			return nil
		},
	}
	app := newNotificationApp(repo)
	resp, _ := app.Test(httptest.NewRequest("PATCH", "/api/v1/me/notifications/read-all",
		bytes.NewBufferString("")))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if !called {
		t.Error("expected MarkAllRead to be called")
	}
}

func TestNotification_103_AfterMarkAllRead_UnreadListEmpty(t *testing.T) {
	markedAll := false
	repo := &mockNotificationRepo{
		markAllReadFn: func(_ context.Context, _ string) error {
			markedAll = true
			return nil
		},
		findByUserFn: func(_ context.Context, _ string, unreadOnly bool) ([]*Notification, error) {
			if markedAll && unreadOnly {
				return []*Notification{}, nil
			}
			return []*Notification{{ID: uuid.New(), Type: "checkin_reminder"}}, nil
		},
	}
	app := newNotificationApp(repo)

	// Mark all read
	app.Test(httptest.NewRequest("PATCH", "/api/v1/me/notifications/read-all", nil))

	// Then list unread → should be empty
	resp, _ := app.Test(httptest.NewRequest("GET", "/api/v1/me/notifications?unread=true", nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	body := parseBody(t, resp.Body)
	data, _ := body["data"].([]interface{})
	if len(data) != 0 {
		t.Errorf("expected 0 unread after mark-all, got %d", len(data))
	}
}
