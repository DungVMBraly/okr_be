package controllers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/BralyVN/okrs-api/controllers"
	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// newMemberApp builds a Fiber app wired with TeamMemberController and test claims.
func newMemberApp(teamRepo *mockTeamRepo, memberRepo *mockMemberRepo) *fiber.App {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	ctrl := controllers.NewTeamMemberController(teamRepo, memberRepo)

	app.Use(func(c *fiber.Ctx) error {
		c.Locals("claims", map[string]interface{}{"username": "testuser"})
		return c.Next()
	})

	app.Get("/api/v1/teams/:teamId/members", ctrl.List)
	app.Post("/api/v1/teams/:teamId/members", ctrl.Add)
	app.Delete("/api/v1/teams/:teamId/members/:memberId", ctrl.Remove)
	return app
}

// ---- List members ----------------------------------------------------

func TestTeamMemberController_List_Success(t *testing.T) {
	teamID := uuid.New()
	memberID := uuid.New()

	teamRepo := &mockTeamRepo{
		findByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.Team, error) {
			return &entities.Team{ID: teamID}, nil
		},
	}
	memberRepo := &mockMemberRepo{
		findAllByTeamFn: func(_ context.Context, _ uuid.UUID, _, _ int) ([]*entities.TeamMember, int64, error) {
			return []*entities.TeamMember{{ID: memberID, TeamID: teamID, Username: "alice", Role: "employee"}}, 1, nil
		},
	}
	app := newMemberApp(teamRepo, memberRepo)

	resp, err := app.Test(httptest.NewRequest("GET", fmt.Sprintf("/api/v1/teams/%s/members", teamID), nil))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
}

func TestTeamMemberController_List_TeamNotFound_Returns404(t *testing.T) {
	teamRepo := &mockTeamRepo{
		findByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.Team, error) {
			return nil, gorm.ErrRecordNotFound
		},
	}
	app := newMemberApp(teamRepo, &mockMemberRepo{})

	resp, _ := app.Test(httptest.NewRequest("GET", fmt.Sprintf("/api/v1/teams/%s/members", uuid.New()), nil))
	if resp.StatusCode != 404 {
		t.Errorf("expected 404, got %d", resp.StatusCode)
	}
}

func TestTeamMemberController_List_InvalidTeamID_Returns400(t *testing.T) {
	app := newMemberApp(&mockTeamRepo{}, &mockMemberRepo{})

	resp, _ := app.Test(httptest.NewRequest("GET", "/api/v1/teams/bad-id/members", nil))
	if resp.StatusCode != 400 {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

// ---- Add member ------------------------------------------------------

func TestTeamMemberController_Add_Success(t *testing.T) {
	teamID := uuid.New()

	teamRepo := &mockTeamRepo{
		findByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.Team, error) {
			return &entities.Team{ID: teamID}, nil
		},
	}
	memberRepo := &mockMemberRepo{
		existsByTeamAndUsernameFn: func(_ context.Context, _ uuid.UUID, _ string) (bool, error) {
			return false, nil
		},
		addFn: func(_ context.Context, _ *entities.TeamMember) error { return nil },
	}
	app := newMemberApp(teamRepo, memberRepo)

	body, _ := json.Marshal(map[string]string{
		"username":     "alice",
		"display_name": "Alice Wonder",
		"role":         "employee",
	})
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/teams/%s/members", teamID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 201 {
		t.Errorf("expected 201, got %d", resp.StatusCode)
	}
}

func TestTeamMemberController_Add_InvalidRole_Returns400(t *testing.T) {
	teamID := uuid.New()
	teamRepo := &mockTeamRepo{
		findByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.Team, error) {
			return &entities.Team{ID: teamID}, nil
		},
	}
	app := newMemberApp(teamRepo, &mockMemberRepo{})

	body, _ := json.Marshal(map[string]string{
		"username": "alice",
		"role":     "manager", // invalid role
	})
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/teams/%s/members", teamID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

func TestTeamMemberController_Add_EmptyUsername_Returns400(t *testing.T) {
	teamID := uuid.New()
	teamRepo := &mockTeamRepo{
		findByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.Team, error) {
			return &entities.Team{ID: teamID}, nil
		},
	}
	app := newMemberApp(teamRepo, &mockMemberRepo{})

	body, _ := json.Marshal(map[string]string{"username": "  ", "role": "employee"})
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/teams/%s/members", teamID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

func TestTeamMemberController_Add_TeamNotFound_Returns404(t *testing.T) {
	teamRepo := &mockTeamRepo{
		findByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.Team, error) {
			return nil, gorm.ErrRecordNotFound
		},
	}
	app := newMemberApp(teamRepo, &mockMemberRepo{})

	body, _ := json.Marshal(map[string]string{"username": "alice", "role": "employee"})
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/teams/%s/members", uuid.New()), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	if resp.StatusCode != 404 {
		t.Errorf("expected 404, got %d", resp.StatusCode)
	}
}

func TestTeamMemberController_Add_DuplicateMember_Returns409(t *testing.T) {
	teamID := uuid.New()

	teamRepo := &mockTeamRepo{
		findByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.Team, error) {
			return &entities.Team{ID: teamID}, nil
		},
	}
	memberRepo := &mockMemberRepo{
		existsByTeamAndUsernameFn: func(_ context.Context, _ uuid.UUID, _ string) (bool, error) {
			return true, nil
		},
	}
	app := newMemberApp(teamRepo, memberRepo)

	body, _ := json.Marshal(map[string]string{"username": "alice", "role": "employee"})
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/teams/%s/members", teamID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	if resp.StatusCode != 409 {
		t.Errorf("expected 409, got %d", resp.StatusCode)
	}
}

func TestTeamMemberController_Add_NoUsername_Returns401(t *testing.T) {
	teamID := uuid.New()
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	ctrl := controllers.NewTeamMemberController(&mockTeamRepo{}, &mockMemberRepo{})
	// no claims injected
	app.Post("/api/v1/teams/:teamId/members", ctrl.Add)

	body, _ := json.Marshal(map[string]string{"username": "alice", "role": "employee"})
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/teams/%s/members", teamID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, _ := app.Test(req)
	if resp.StatusCode != 401 {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
}

// ---- Remove member ---------------------------------------------------

func TestTeamMemberController_Remove_Success(t *testing.T) {
	teamID := uuid.New()
	memberID := uuid.New()

	memberRepo := &mockMemberRepo{
		findByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.TeamMember, error) {
			return &entities.TeamMember{ID: memberID, TeamID: teamID}, nil
		},
		softDeleteFn: func(_ context.Context, _ uuid.UUID) error { return nil },
	}
	app := newMemberApp(&mockTeamRepo{}, memberRepo)

	resp, err := app.Test(httptest.NewRequest(
		"DELETE",
		fmt.Sprintf("/api/v1/teams/%s/members/%s", teamID, memberID),
		nil,
	))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
	b := parseBody(t, resp.Body)
	data, _ := b["data"].(map[string]interface{})
	if data["message"] != "member removed" {
		t.Errorf("unexpected message: %v", data["message"])
	}
}

func TestTeamMemberController_Remove_MemberNotFound_Returns404(t *testing.T) {
	memberRepo := &mockMemberRepo{
		findByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.TeamMember, error) {
			return nil, gorm.ErrRecordNotFound
		},
	}
	app := newMemberApp(&mockTeamRepo{}, memberRepo)

	resp, _ := app.Test(httptest.NewRequest(
		"DELETE",
		fmt.Sprintf("/api/v1/teams/%s/members/%s", uuid.New(), uuid.New()),
		nil,
	))
	if resp.StatusCode != 404 {
		t.Errorf("expected 404, got %d", resp.StatusCode)
	}
}

func TestTeamMemberController_Remove_MemberBelongsToDifferentTeam_Returns404(t *testing.T) {
	memberID := uuid.New()
	otherTeamID := uuid.New()

	memberRepo := &mockMemberRepo{
		findByIDFn: func(_ context.Context, _ uuid.UUID) (*entities.TeamMember, error) {
			// member's TeamID is otherTeamID, not the requested teamID
			return &entities.TeamMember{ID: memberID, TeamID: otherTeamID}, nil
		},
	}
	app := newMemberApp(&mockTeamRepo{}, memberRepo)

	resp, _ := app.Test(httptest.NewRequest(
		"DELETE",
		fmt.Sprintf("/api/v1/teams/%s/members/%s", uuid.New(), memberID),
		nil,
	))
	if resp.StatusCode != 404 {
		t.Errorf("expected 404, got %d", resp.StatusCode)
	}
}

func TestTeamMemberController_Remove_InvalidMemberID_Returns400(t *testing.T) {
	app := newMemberApp(&mockTeamRepo{}, &mockMemberRepo{})

	resp, _ := app.Test(httptest.NewRequest(
		"DELETE",
		fmt.Sprintf("/api/v1/teams/%s/members/not-a-uuid", uuid.New()),
		nil,
	))
	if resp.StatusCode != 400 {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}

func TestTeamMemberController_Remove_InvalidTeamID_Returns400(t *testing.T) {
	app := newMemberApp(&mockTeamRepo{}, &mockMemberRepo{})

	resp, _ := app.Test(httptest.NewRequest(
		"DELETE",
		fmt.Sprintf("/api/v1/teams/bad-id/members/%s", uuid.New()),
		nil,
	))
	if resp.StatusCode != 400 {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
}
