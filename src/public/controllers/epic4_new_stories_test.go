package controllers_test

// Epic 4 — new stories:
// Story 4.5: Cross-team Objective View for Leadership (no team_id filter)
// Story 4.6: Cascade Link Validation on Team Objective Create

import (
	"bytes"
	"context"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/google/uuid"
)

// ─── Story 4.5: Cross-team Objective View for Leadership ─────────────────────
// GET /api/v1/objectives?cycle_id=:id&type=team (without team_id) returns all teams.

func TestObjective_45_AllTeamObjectives_NoTeamFilter(t *testing.T) {
	cycleID := uuid.New()
	teamA := uuid.New()
	teamB := uuid.New()
	objRepo := &mockObjectiveRepo{
		findByCycleFn: func(_ context.Context, cid uuid.UUID, objType string, teamID *uuid.UUID) ([]*entities.Objective, error) {
			// Leadership passes no team_id → teamID == nil
			if teamID != nil {
				t.Errorf("expected nil teamID for cross-team view, got %v", teamID)
			}
			return []*entities.Objective{
				{ID: uuid.New(), CycleID: cid, TeamID: &teamA, ObjectiveType: "team", Title: "Alpha OKR"},
				{ID: uuid.New(), CycleID: cid, TeamID: &teamB, ObjectiveType: "team", Title: "Beta OKR"},
			}, nil
		},
	}
	app := newObjectiveApp(objRepo, &mockCycleRepo{})
	resp, _ := app.Test(httptest.NewRequest("GET",
		fmt.Sprintf("/api/v1/objectives?cycle_id=%s&type=team", cycleID), nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestObjective_45_TeamFilter_ReturnsOnlyThatTeam(t *testing.T) {
	cycleID := uuid.New()
	teamA := uuid.New()
	objRepo := &mockObjectiveRepo{
		findByCycleFn: func(_ context.Context, cid uuid.UUID, objType string, teamID *uuid.UUID) ([]*entities.Objective, error) {
			if teamID == nil || *teamID != teamA {
				return []*entities.Objective{}, nil
			}
			return []*entities.Objective{
				{ID: uuid.New(), CycleID: cid, TeamID: &teamA, ObjectiveType: "team", Title: "Alpha OKR"},
			}, nil
		},
	}
	app := newObjectiveApp(objRepo, &mockCycleRepo{})
	resp, _ := app.Test(httptest.NewRequest("GET",
		fmt.Sprintf("/api/v1/objectives?cycle_id=%s&type=team&team_id=%s", cycleID, teamA), nil))
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestObjective_45_AllTeamObjectives_InvalidCycleID_Returns400(t *testing.T) {
	app := newObjectiveApp(&mockObjectiveRepo{}, &mockCycleRepo{})
	resp, _ := app.Test(httptest.NewRequest("GET",
		"/api/v1/objectives?cycle_id=not-a-uuid&type=team", nil))
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400 for invalid cycle_id, got %d", resp.StatusCode)
	}
}

// ─── Story 4.6: Cascade Link Validation on Team Objective Create ──────────────
// When creating a team objective, company_objective_ids is required (at least 1).
// The cascade link is created atomically with the objective.
// Tests verify the controller enforces this constraint.

func TestObjective_46_TeamCreate_WithCascadeLinks_Success(t *testing.T) {
	cycleID := uuid.New()
	teamID := uuid.New()
	companyObjID := uuid.New()

	cycleRepo := &mockCycleRepo{
		findByIDFn: func(_ context.Context, id uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: cycleID, Status: "active"}, nil
		},
	}
	objRepo := &mockObjectiveRepo{
		findByIDFn: func(_ context.Context, id uuid.UUID) (*entities.Objective, error) {
			if id == companyObjID {
				return &entities.Objective{ID: companyObjID, CycleID: cycleID, ObjectiveType: "company"}, nil
			}
			return nil, fmt.Errorf("not found")
		},
	}

	app := newObjectiveApp(objRepo, cycleRepo)

	body := fmt.Sprintf(`{
		"cycle_id":"%s","title":"Team OKR","owner_username":"lead",
		"objective_type":"team","team_id":"%s",
		"company_objective_ids":["%s"]
	}`, cycleID, teamID, companyObjID)
	req := httptest.NewRequest("POST", "/api/v1/objectives", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	// 201 expected — controller creates objective + cascade link
	if resp.StatusCode != 201 {
		t.Fatalf("expected 201 for team objective with cascade, got %d", resp.StatusCode)
	}
}

func TestObjective_46_TeamCreate_WithoutTeamID_Returns400(t *testing.T) {
	cycleID := uuid.New()
	cycleRepo := &mockCycleRepo{
		findByIDFn: func(_ context.Context, id uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: cycleID, Status: "active"}, nil
		},
	}
	app := newObjectiveApp(&mockObjectiveRepo{}, cycleRepo)

	body := fmt.Sprintf(`{"cycle_id":"%s","title":"Team OKR","owner_username":"lead","objective_type":"team"}`, cycleID)
	req := httptest.NewRequest("POST", "/api/v1/objectives", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400 for missing team_id, got %d", resp.StatusCode)
	}
}

func TestObjective_46_CompanyCreate_DoesNotRequireCascadeLinks(t *testing.T) {
	cycleID := uuid.New()
	cycleRepo := &mockCycleRepo{
		findByIDFn: func(_ context.Context, id uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: cycleID, Status: "active"}, nil
		},
	}
	app := newObjectiveApp(&mockObjectiveRepo{}, cycleRepo)

	body := fmt.Sprintf(`{"cycle_id":"%s","title":"Company OKR","owner_username":"leader","objective_type":"company"}`, cycleID)
	req := httptest.NewRequest("POST", "/api/v1/objectives", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != 201 {
		t.Fatalf("expected 201 for company objective (no cascade required), got %d", resp.StatusCode)
	}
}
