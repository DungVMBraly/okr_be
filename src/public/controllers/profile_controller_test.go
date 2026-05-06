package controllers_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/BralyVN/okrs-api/controllers"
	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/gofiber/fiber/v2"
)

func newProfileApp(repo *mockMemberRepo) *fiber.App {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	ctrl := controllers.NewProfileController(repo, &mockKRRepo{}, &mockCheckinRepo{}, &mockObjectiveRepo{}, &mockTeamRepo{})
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("claims", map[string]interface{}{"username": "testuser", "role_global": "admin"})
		return c.Next()
	})
	app.Get("/api/v1/me", ctrl.GetMe)
	return app
}

func newProfileAppWithClaims(repo *mockMemberRepo, claims map[string]interface{}) *fiber.App {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	ctrl := controllers.NewProfileController(repo, &mockKRRepo{}, &mockCheckinRepo{}, &mockObjectiveRepo{}, &mockTeamRepo{})
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("claims", claims)
		return c.Next()
	})
	app.Get("/api/v1/me", ctrl.GetMe)
	return app
}

func TestProfileController_GetMe_Success(t *testing.T) {
	repo := &mockMemberRepo{
		findAllByUsernameFn: func(ctx context.Context, username string) ([]*entities.TeamMemberWithTeam, error) {
			return []*entities.TeamMemberWithTeam{
				{TeamID: "team-1", TeamName: "Engineering", Role: "team_lead"},
			}, nil
		},
	}
	app := newProfileApp(repo)

	req := httptest.NewRequest("GET", "/api/v1/me", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(body, &result)

	data := result["data"].(map[string]interface{})
	if data["username"] != "testuser" {
		t.Errorf("expected username=testuser, got %v", data["username"])
	}
	if data["system_role"] != "admin" {
		t.Errorf("expected system_role=admin, got %v", data["system_role"])
	}
	teams := data["teams"].([]interface{})
	if len(teams) != 1 {
		t.Fatalf("expected 1 team, got %d", len(teams))
	}
}

func TestProfileController_GetMe_EmptyTeams(t *testing.T) {
	repo := &mockMemberRepo{
		findAllByUsernameFn: func(ctx context.Context, username string) ([]*entities.TeamMemberWithTeam, error) {
			return []*entities.TeamMemberWithTeam{}, nil
		},
	}
	app := newProfileApp(repo)

	req := httptest.NewRequest("GET", "/api/v1/me", nil)
	resp, _ := app.Test(req)
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(body, &result)

	data := result["data"].(map[string]interface{})
	teams, ok := data["teams"].([]interface{})
	if !ok {
		t.Fatal("teams should be an array, not null")
	}
	if len(teams) != 0 {
		t.Errorf("expected 0 teams, got %d", len(teams))
	}
}

func TestProfileController_GetMe_RepoError(t *testing.T) {
	repo := &mockMemberRepo{
		findAllByUsernameFn: func(ctx context.Context, username string) ([]*entities.TeamMemberWithTeam, error) {
			return nil, errors.New("db error")
		},
	}
	app := newProfileApp(repo)

	req := httptest.NewRequest("GET", "/api/v1/me", nil)
	resp, _ := app.Test(req)
	if resp.StatusCode != 500 {
		t.Fatalf("expected 500, got %d", resp.StatusCode)
	}
}

func TestProfileController_GetMe_NoUsername_Returns401(t *testing.T) {
	repo := &mockMemberRepo{}
	app := newProfileAppWithClaims(repo, map[string]interface{}{})

	req := httptest.NewRequest("GET", "/api/v1/me", nil)
	resp, _ := app.Test(req)
	if resp.StatusCode != 401 {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}

func TestProfileController_GetMe_SystemRole_Member(t *testing.T) {
	repo := &mockMemberRepo{}
	app := newProfileAppWithClaims(repo, map[string]interface{}{
		"username":    "bob",
		"role_global": "member-sso",
	})

	req := httptest.NewRequest("GET", "/api/v1/me", nil)
	resp, _ := app.Test(req)
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(body, &result)
	data := result["data"].(map[string]interface{})
	// "member-sso" doesn't match any privileged keyword, falls through to raw value
	if data["system_role"] == "" {
		t.Error("system_role should not be empty")
	}
}
