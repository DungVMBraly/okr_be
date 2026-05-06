package controllers_test

// RBAC Integration Tests — Stories 9.1 + 9.2
//
// User matrix:
//   admin_user  role_global:[admin-sso]   → full access
//   leader_user role_global:[member-sso]  → company objectives; no cycles/teams write
//   lead_teamA  team_lead of Team Alpha   → manage Alpha OKRs only
//   lead_teamB  team_lead of Team Beta    → manage Beta OKRs only
//   emp_alice   employee, assigned to KR Alpha → checkin KR Alpha only
//   emp_bob     employee, NOT assigned anywhere → no checkin

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/BralyVN/okrs-api/controllers"
	"github.com/BralyVN/okrs-api/middlewares"
	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// ─── seed UUIDs ───────────────────────────────────────────────────────────────
var (
	rbacTeamAlpha  = uuid.MustParse("aaaaaaaa-0001-0001-0001-000000000001")
	rbacTeamBeta   = uuid.MustParse("aaaaaaaa-0002-0002-0002-000000000002")
	rbacCycle      = uuid.MustParse("cccccccc-0001-0001-0001-000000000001")
	rbacObjCompany = uuid.MustParse("eeeeeeee-0001-0001-0001-000000000001")
	rbacObjAlpha   = uuid.MustParse("eeeeeeee-0002-0002-0002-000000000002")
	rbacObjBeta    = uuid.MustParse("eeeeeeee-0003-0003-0003-000000000003")
	rbacKRAlpha    = uuid.MustParse("ffffffff-0002-0002-0002-000000000002")
	rbacKRBeta     = uuid.MustParse("ffffffff-0003-0003-0003-000000000003")
)

// ─── claims factories ─────────────────────────────────────────────────────────
func rbacAdminClaims() map[string]interface{} {
	return map[string]interface{}{"username": "admin_user", "preferred_username": "admin_user", "role_global": []interface{}{"admin-sso"}}
}
func rbacLeaderClaims() map[string]interface{} {
	return map[string]interface{}{"username": "leader_user", "preferred_username": "leader_user", "role_global": []interface{}{"member-sso"}}
}
func rbacLeadAlpha() map[string]interface{} {
	return map[string]interface{}{"username": "lead_teamA", "preferred_username": "lead_teamA", "role_global": []interface{}{}}
}
func rbacLeadBeta() map[string]interface{} {
	return map[string]interface{}{"username": "lead_teamB", "preferred_username": "lead_teamB", "role_global": []interface{}{}}
}
func rbacAlice() map[string]interface{} {
	return map[string]interface{}{"username": "emp_alice", "preferred_username": "emp_alice", "role_global": []interface{}{}}
}
func rbacBob() map[string]interface{} {
	return map[string]interface{}{"username": "emp_bob", "preferred_username": "emp_bob", "role_global": []interface{}{}}
}

// ─── build test app with full RBAC middleware stack ───────────────────────────
func buildRBACApp(claims map[string]interface{}) *fiber.App {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Use(func(c *fiber.Ctx) error {
		c.Locals("claims", claims)
		return c.Next()
	})

	// team memberships: Alpha → leadA(team_lead), alice(employee), bob(employee)
	//                   Beta  → leadB(team_lead)
	teamRole := func(teamID uuid.UUID, username string) string {
		switch {
		case teamID == rbacTeamAlpha && username == "lead_teamA":
			return "team_lead"
		case teamID == rbacTeamAlpha && (username == "emp_alice" || username == "emp_bob"):
			return "employee"
		case teamID == rbacTeamBeta && username == "lead_teamB":
			return "team_lead"
		}
		return ""
	}

	// objectives lookup
	ptrAlpha := rbacTeamAlpha
	ptrBeta := rbacTeamBeta
	objsByID := map[uuid.UUID]*entities.Objective{
		rbacObjCompany: {ID: rbacObjCompany, CycleID: rbacCycle, ObjectiveType: "company"},
		rbacObjAlpha:   {ID: rbacObjAlpha, CycleID: rbacCycle, TeamID: &ptrAlpha, ObjectiveType: "team"},
		rbacObjBeta:    {ID: rbacObjBeta, CycleID: rbacCycle, TeamID: &ptrBeta, ObjectiveType: "team"},
	}
	krsByID := map[uuid.UUID]*entities.KeyResult{
		rbacKRAlpha: {ID: rbacKRAlpha, ObjectiveID: rbacObjAlpha},
		rbacKRBeta:  {ID: rbacKRBeta, ObjectiveID: rbacObjBeta},
	}
	// alice is assigned to KR Alpha; bob has no assignments
	assignments := map[uuid.UUID]map[string]bool{
		rbacKRAlpha: {"emp_alice": true},
	}

	teamRepo := &mockTeamRepo{
		getTeamRoleFn: func(ctx context.Context, teamID uuid.UUID, username string) (string, error) {
			return teamRole(teamID, username), nil
		},
		findMembershipsByUsernameFn: func(ctx context.Context, username string) ([]*entities.TeamMember, error) {
			var out []*entities.TeamMember
			for _, teamID := range []uuid.UUID{rbacTeamAlpha, rbacTeamBeta} {
				if r := teamRole(teamID, username); r != "" {
					tid := teamID
					out = append(out, &entities.TeamMember{TeamID: tid, Username: username, Role: r})
				}
			}
			return out, nil
		},
	}
	objRepo := &mockObjectiveRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.Objective, error) {
			if o, ok := objsByID[id]; ok {
				return o, nil
			}
			return nil, fmt.Errorf("not found")
		},
	}
	krRepo := &mockKRRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.KeyResult, error) {
			if kr, ok := krsByID[id]; ok {
				return kr, nil
			}
			return nil, fmt.Errorf("not found")
		},
	}
	assigneeRepo := &mockKRAssigneeRepo{
		isAssignedFn: func(ctx context.Context, krID uuid.UUID, username string) (bool, error) {
			if set, ok := assignments[krID]; ok {
				return set[username], nil
			}
			return false, nil
		},
	}
	cycleRepo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: id, Status: "active"}, nil
		},
	}

	teamMW := middlewares.NewTeamRoleMiddleware(teamRepo, objRepo, krRepo, assigneeRepo)

	// ── Cycle routes ──────────────────────────────────────────────────
	cycleCtrl := controllers.NewOKRCycleController(cycleRepo, &mockAuditRepo{}, &mockSnapshotRepo{}, objRepo, krRepo, &mockCheckinRepo{})
	cycles := app.Group("/api/v1/okr-cycles")
	cycles.Get("/", cycleCtrl.List)
	cycles.Get("/:id", cycleCtrl.GetByID)
	cycles.Post("/", middlewares.RequireSystemRole("admin"), cycleCtrl.Create)
	cycles.Put("/:id", middlewares.RequireSystemRole("admin"), cycleCtrl.Update)
	cycles.Delete("/:id", middlewares.RequireSystemRole("admin"), cycleCtrl.Delete)
	cycles.Post("/:id/transition", middlewares.RequireSystemRole("admin"), cycleCtrl.Transition)

	// ── Team routes ───────────────────────────────────────────────────
	teamCtrl := controllers.NewTeamController(teamRepo)
	teams := app.Group("/api/v1/teams")
	teams.Get("/", teamCtrl.List)
	teams.Post("/", middlewares.RequireSystemRole("admin"), teamCtrl.Create)
	teams.Put("/:id", middlewares.RequireSystemRole("admin"), teamCtrl.Update)
	teams.Delete("/:id", middlewares.RequireSystemRole("admin"), teamCtrl.Delete)

	// ── Objective routes ──────────────────────────────────────────────
	objCtrl := controllers.NewObjectiveController(objRepo, cycleRepo, teamRepo)
	objectives := app.Group("/api/v1/objectives")
	objectives.Get("/:id", objCtrl.GetByID)
	objectives.Post("/", middlewares.RequireSystemRole("admin", "leadership"), objCtrl.Create)
	objectives.Put("/:id", teamMW.RequireTeamLeadForObjective(), objCtrl.Update)
	objectives.Delete("/:id", teamMW.RequireTeamLeadForObjective(), objCtrl.Delete)
	objectives.Post("/:id/cancel", middlewares.RequireSystemRole("admin", "leadership"), objCtrl.CancelObjective)

	// ── KR routes ─────────────────────────────────────────────────────
	krCtrl := controllers.NewKeyResultController(krRepo, objRepo, cycleRepo)
	keyResults := app.Group("/api/v1/key-results")
	keyResults.Get("/:id", krCtrl.GetByID)
	keyResults.Put("/:id", teamMW.RequireTeamLeadForKR(), krCtrl.Update)
	keyResults.Delete("/:id", teamMW.RequireTeamLeadForKR(), krCtrl.Delete)
	keyResults.Post("/:id/cancel", middlewares.RequireSystemRole("admin", "leadership"), krCtrl.CancelKR)

	// ── Checkin routes ────────────────────────────────────────────────
	checkinCtrl := controllers.NewCheckinController(&mockCheckinRepo{}, krRepo, objRepo, cycleRepo)
	keyResults.Post("/:id/checkins", teamMW.RequireAssigneeForCheckin(), checkinCtrl.SubmitCheckin)

	return app
}

// ─── test helper ─────────────────────────────────────────────────────────────
func rbacAssert(t *testing.T, label string, app *fiber.App, method, path, body string, want int) {
	t.Helper()
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	resp, err := app.Test(req, 5000)
	if err != nil {
		t.Fatalf("[%s] request error: %v", label, err)
	}
	icon := "✓"
	if resp.StatusCode != want {
		icon = "✗"
		t.Errorf("[%s] %s %s → got %d, want %d", label, method, path, resp.StatusCode, want)
	}
	t.Logf("%s [%s] %s %s → %d", icon, label, method, path, resp.StatusCode)
}

// ═══════════════════════════════════════════════════════════════════════════
// Story 9.1 — System Role Enforcement
// ═══════════════════════════════════════════════════════════════════════════

// AC1: Admin bypasses all restrictions
func TestRBAC_91_Admin_FullAccess(t *testing.T) {
	app := buildRBACApp(rbacAdminClaims())
	cycleBody := `{"name":"Test Cycle","year":2026,"quarter":3,"start_date":"2026-07-01","end_date":"2026-09-30"}`
	teamBody := `{"name":"New Team"}`
	objBody := fmt.Sprintf(`{"cycle_id":"%s","title":"OBJ","objective_type":"company","owner_username":"admin_user"}`, rbacCycle)

	rbacAssert(t, "admin→POST cycle", app, "POST", "/api/v1/okr-cycles", cycleBody, 201)
	rbacAssert(t, "admin→POST team", app, "POST", "/api/v1/teams", teamBody, 201)
	rbacAssert(t, "admin→POST obj", app, "POST", "/api/v1/objectives", objBody, 201)
	rbacAssert(t, "admin→GET cycles (read)", app, "GET", "/api/v1/okr-cycles", "", 200)
}

// AC2+3: Employee cannot write teams or cycles
func TestRBAC_91_Employee_NoWriteTeamsCycles(t *testing.T) {
	app := buildRBACApp(rbacAlice())
	cycleBody := `{"name":"Hack","year":2026,"quarter":3,"start_date":"2026-07-01","end_date":"2026-09-30"}`
	teamBody := `{"name":"Rogue"}`
	objBody := fmt.Sprintf(`{"cycle_id":"%s","title":"H","objective_type":"company","owner_username":"emp_alice"}`, rbacCycle)

	rbacAssert(t, "employee→POST cycle→403", app, "POST", "/api/v1/okr-cycles", cycleBody, 403)
	rbacAssert(t, "employee→POST team→403", app, "POST", "/api/v1/teams", teamBody, 403)
	rbacAssert(t, "employee→POST obj→403", app, "POST", "/api/v1/objectives", objBody, 403)
	rbacAssert(t, "employee→GET cycles (ok)", app, "GET", "/api/v1/okr-cycles", "", 200)
}

// AC5+6: Leadership creates company obj but cannot create cycle
func TestRBAC_91_Leadership_ObjectiveYes_CycleNo(t *testing.T) {
	app := buildRBACApp(rbacLeaderClaims())
	cycleBody := `{"name":"L","year":2026,"quarter":3,"start_date":"2026-07-01","end_date":"2026-09-30"}`
	objBody := fmt.Sprintf(`{"cycle_id":"%s","title":"Company OBJ","objective_type":"company","owner_username":"leader_user"}`, rbacCycle)

	rbacAssert(t, "leadership→POST cycle→403", app, "POST", "/api/v1/okr-cycles", cycleBody, 403)
	rbacAssert(t, "leadership→POST company obj→201", app, "POST", "/api/v1/objectives", objBody, 201)
}

// AC8: Leadership can cancel objectives (passes RBAC; business logic may reject based on cycle status)
// Employee always blocked at RBAC gate (403)
func TestRBAC_91_Cancel_LeadershipVsEmployee(t *testing.T) {
	path := fmt.Sprintf("/api/v1/objectives/%s/cancel", rbacObjAlpha)
	cancelBody := `{"reason":"Không còn phù hợp"}`

	// Leadership passes RBAC gate → reaches business logic → 409 because cycle is "active" (requires "reviewing")
	// 409 ≠ 403, proving RBAC let leadership through
	rbacAssert(t, "leadership→cancel obj→409 (RBAC passed, business rejected)", buildRBACApp(rbacLeaderClaims()), "POST", path, cancelBody, 409)
	// Employee hit RBAC gate → 403 immediately
	rbacAssert(t, "employee→cancel obj→403 (RBAC blocked)", buildRBACApp(rbacAlice()), "POST", path, cancelBody, 403)
}

// buildRBACAppReviewing is like buildRBACApp but with the cycle in "reviewing" status (for cancel tests)
func buildRBACAppReviewing(claims map[string]interface{}) *fiber.App {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Use(func(c *fiber.Ctx) error { c.Locals("claims", claims); return c.Next() })

	ptrAlpha := rbacTeamAlpha
	ptrBeta := rbacTeamBeta
	objsByID := map[uuid.UUID]*entities.Objective{
		rbacObjAlpha: {ID: rbacObjAlpha, CycleID: rbacCycle, TeamID: &ptrAlpha, ObjectiveType: "team"},
		rbacObjBeta:  {ID: rbacObjBeta, CycleID: rbacCycle, TeamID: &ptrBeta, ObjectiveType: "team"},
	}
	objRepo := &mockObjectiveRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.Objective, error) {
			if o, ok := objsByID[id]; ok {
				return o, nil
			}
			return nil, fmt.Errorf("not found")
		},
	}
	cycleRepo := &mockCycleRepo{
		findByIDFn: func(ctx context.Context, id uuid.UUID) (*entities.OKRCycle, error) {
			return &entities.OKRCycle{ID: id, Status: "reviewing"}, nil
		},
	}
	objCtrl := controllers.NewObjectiveController(objRepo, cycleRepo, &mockTeamRepo{})
	objectives := app.Group("/api/v1/objectives")
	objectives.Post("/:id/cancel", middlewares.RequireSystemRole("admin", "leadership"), objCtrl.CancelObjective)
	return app
}

func TestRBAC_91_Cancel_LeadershipApprovedByReviewingCycle(t *testing.T) {
	path := fmt.Sprintf("/api/v1/objectives/%s/cancel", rbacObjAlpha)
	cancelBody := `{"reason":"Không còn phù hợp"}`
	rbacAssert(t, "leadership→cancel obj (reviewing cycle)→200",
		buildRBACAppReviewing(rbacLeaderClaims()), "POST", path, cancelBody, 200)
	rbacAssert(t, "admin→cancel obj (reviewing cycle)→200",
		buildRBACAppReviewing(rbacAdminClaims()), "POST", path, cancelBody, 200)
}

// AC3+4: Admin can transition cycle; leadership and employee cannot
func TestRBAC_91_CycleTransition_AdminOnly(t *testing.T) {
	path := fmt.Sprintf("/api/v1/okr-cycles/%s/transition", rbacCycle)
	body := `{"status":"reviewing"}`

	rbacAssert(t, "admin→transition→200", buildRBACApp(rbacAdminClaims()), "POST", path, body, 200)
	rbacAssert(t, "leadership→transition→403", buildRBACApp(rbacLeaderClaims()), "POST", path, body, 403)
	rbacAssert(t, "employee→transition→403", buildRBACApp(rbacAlice()), "POST", path, body, 403)
}

// ═══════════════════════════════════════════════════════════════════════════
// Story 9.2 — Team-Scoped Role Enforcement
// ═══════════════════════════════════════════════════════════════════════════

// AC1+2: Team Lead Alpha can update/delete Alpha obj; NOT Beta obj
func TestRBAC_92_TeamLead_OwnTeamVsOtherTeam_Objective(t *testing.T) {
	app := buildRBACApp(rbacLeadAlpha())
	upd := `{"title":"Updated"}`

	rbacAssert(t, "leadA→PUT obj Alpha→200", app, "PUT", fmt.Sprintf("/api/v1/objectives/%s", rbacObjAlpha), upd, 200)
	rbacAssert(t, "leadA→DELETE obj Alpha→200", app, "DELETE", fmt.Sprintf("/api/v1/objectives/%s", rbacObjAlpha), "", 200)
	rbacAssert(t, "leadA→PUT obj Beta→403", app, "PUT", fmt.Sprintf("/api/v1/objectives/%s", rbacObjBeta), upd, 403)
	rbacAssert(t, "leadA→DELETE obj Beta→403", app, "DELETE", fmt.Sprintf("/api/v1/objectives/%s", rbacObjBeta), "", 403)
}

// AC10: Team Lead cannot modify company objective
func TestRBAC_92_TeamLead_CannotModifyCompanyObjective(t *testing.T) {
	app := buildRBACApp(rbacLeadAlpha())
	rbacAssert(t, "leadA→PUT company obj→403", app, "PUT",
		fmt.Sprintf("/api/v1/objectives/%s", rbacObjCompany), `{"title":"Hack"}`, 403)
}

// AC4: Regular employee cannot update/delete objectives at all
func TestRBAC_92_Employee_NoObjectiveWrite(t *testing.T) {
	app := buildRBACApp(rbacAlice())
	rbacAssert(t, "alice→PUT Alpha obj→403", app, "PUT",
		fmt.Sprintf("/api/v1/objectives/%s", rbacObjAlpha), `{"title":"Hack"}`, 403)
	rbacAssert(t, "alice→DELETE Alpha obj→403", app, "DELETE",
		fmt.Sprintf("/api/v1/objectives/%s", rbacObjAlpha), "", 403)
}

// AC11: Team Lead can update/delete KR in own team; not other team
func TestRBAC_92_TeamLead_KRManagement(t *testing.T) {
	appA := buildRBACApp(rbacLeadAlpha())
	upd := `{"title":"Updated KR","owner_username":"lead_teamA"}`
	rbacAssert(t, "leadA→PUT KR Alpha→200", appA, "PUT", fmt.Sprintf("/api/v1/key-results/%s", rbacKRAlpha), upd, 200)
	rbacAssert(t, "leadA→PUT KR Beta→403", appA, "PUT", fmt.Sprintf("/api/v1/key-results/%s", rbacKRBeta), upd, 403)
	rbacAssert(t, "leadA→DELETE KR Alpha→200", appA, "DELETE", fmt.Sprintf("/api/v1/key-results/%s", rbacKRAlpha), "", 200)
	rbacAssert(t, "leadA→DELETE KR Beta→403", appA, "DELETE", fmt.Sprintf("/api/v1/key-results/%s", rbacKRBeta), "", 403)
}

// AC5: Employee cannot manage KRs
func TestRBAC_92_Employee_NoKRWrite(t *testing.T) {
	app := buildRBACApp(rbacAlice())
	rbacAssert(t, "alice→PUT KR Alpha→403", app, "PUT",
		fmt.Sprintf("/api/v1/key-results/%s", rbacKRAlpha), `{"title":"Hack"}`, 403)
	rbacAssert(t, "alice→DELETE KR Alpha→403", app, "DELETE",
		fmt.Sprintf("/api/v1/key-results/%s", rbacKRAlpha), "", 403)
}

// AC6: Employee assigned to KR can submit checkin
func TestRBAC_92_Employee_AssignedCheckin_Allowed(t *testing.T) {
	app := buildRBACApp(rbacAlice())
	rbacAssert(t, "alice→checkin KR Alpha (assigned)→201", app, "POST",
		fmt.Sprintf("/api/v1/key-results/%s/checkins", rbacKRAlpha),
		`{"progress":60,"note":"On track"}`, 201)
}

// AC7: Employee NOT assigned cannot checkin
func TestRBAC_92_Employee_UnassignedCheckin_Blocked(t *testing.T) {
	app := buildRBACApp(rbacBob())
	rbacAssert(t, "bob→checkin KR Alpha (not assigned)→403", app, "POST",
		fmt.Sprintf("/api/v1/key-results/%s/checkins", rbacKRAlpha),
		`{"progress":30,"note":"Try"}`, 403)
	rbacAssert(t, "bob→checkin KR Beta (not assigned)→403", app, "POST",
		fmt.Sprintf("/api/v1/key-results/%s/checkins", rbacKRBeta),
		`{"progress":30,"note":"Try"}`, 403)
}

// AC8: Team Lead can checkin any KR in their team
func TestRBAC_92_TeamLead_CanCheckinOwnTeamKR(t *testing.T) {
	app := buildRBACApp(rbacLeadAlpha())
	rbacAssert(t, "leadA→checkin KR Alpha (own team)→201", app, "POST",
		fmt.Sprintf("/api/v1/key-results/%s/checkins", rbacKRAlpha),
		`{"progress":75,"note":"Progress"}`, 201)
}

// AC9: Admin bypasses all team-scoped checks
func TestRBAC_92_Admin_BypassesTeamScope(t *testing.T) {
	app := buildRBACApp(rbacAdminClaims())
	rbacAssert(t, "admin→PUT obj Beta→200", app, "PUT",
		fmt.Sprintf("/api/v1/objectives/%s", rbacObjBeta), `{"title":"Admin"}`, 200)
	rbacAssert(t, "admin→PUT KR Beta→200", app, "PUT",
		fmt.Sprintf("/api/v1/key-results/%s", rbacKRBeta), `{"title":"Admin KR","owner_username":"admin_user"}`, 200)
	rbacAssert(t, "admin→checkin KR Beta→201", app, "POST",
		fmt.Sprintf("/api/v1/key-results/%s/checkins", rbacKRBeta),
		`{"progress":50,"note":"Admin check"}`, 201)
}

// AC10 (read routes): All authenticated users can read
func TestRBAC_ReadRoutesOpenToAll(t *testing.T) {
	for _, tc := range []struct {
		name   string
		claims map[string]interface{}
	}{
		{"admin", rbacAdminClaims()},
		{"leadership", rbacLeaderClaims()},
		{"lead_teamA", rbacLeadAlpha()},
		{"alice", rbacAlice()},
		{"bob", rbacBob()},
	} {
		app := buildRBACApp(tc.claims)
		rbacAssert(t, tc.name+"→GET cycles", app, "GET", "/api/v1/okr-cycles", "", 200)
		rbacAssert(t, tc.name+"→GET teams", app, "GET", "/api/v1/teams", "", 200)
		rbacAssert(t, tc.name+"→GET obj Alpha", app, "GET",
			fmt.Sprintf("/api/v1/objectives/%s", rbacObjAlpha), "", 200)
		rbacAssert(t, tc.name+"→GET KR Alpha", app, "GET",
			fmt.Sprintf("/api/v1/key-results/%s", rbacKRAlpha), "", 200)
	}
}
