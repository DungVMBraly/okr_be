package middlewares

import (
	"github.com/BralyVN/optima-enduser-backend-core/port"
	"github.com/BralyVN/optima-enduser-backend-core/share"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// TeamRoleMiddleware provides team-scoped authorization checks.
type TeamRoleMiddleware struct {
	teamRepo       port.ITeamRepository
	objectiveRepo  port.IObjectiveRepository
	krRepo         port.IKeyResultRepository
	krAssigneeRepo port.IKRAssigneeRepository
}

func NewTeamRoleMiddleware(
	teamRepo port.ITeamRepository,
	objectiveRepo port.IObjectiveRepository,
	krRepo port.IKeyResultRepository,
	krAssigneeRepo port.IKRAssigneeRepository,
) *TeamRoleMiddleware {
	return &TeamRoleMiddleware{
		teamRepo:       teamRepo,
		objectiveRepo:  objectiveRepo,
		krRepo:         krRepo,
		krAssigneeRepo: krAssigneeRepo,
	}
}

func teamForbidden(c *fiber.Ctx) error {
	return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
		"success": false,
		"error":   "insufficient permissions",
	})
}

func extractUsername(claims map[string]interface{}) string {
	if u, ok := claims["preferred_username"].(string); ok && u != "" {
		return u
	}
	if u, ok := claims["username"].(string); ok && u != "" {
		return u
	}
	return ""
}

// RequireTeamLeadForObjective checks that the caller is the team lead of the
// team that owns the objective identified by ":id".
func (m *TeamRoleMiddleware) RequireTeamLeadForObjective() fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims, ok := c.Locals("claims").(map[string]interface{})
		if !ok || claims == nil {
			return teamForbidden(c)
		}
		if share.IsAdmin(claims) {
			return c.Next()
		}
		username := extractUsername(claims)
		if username == "" {
			return teamForbidden(c)
		}

		objID, err := uuid.Parse(c.Params("id"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error":   "invalid objective id",
			})
		}

		obj, err := m.objectiveRepo.FindByID(c.Context(), objID)
		if err != nil || obj == nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"success": false,
				"error":   "objective not found",
			})
		}

		if obj.TeamID == nil {
			return teamForbidden(c)
		}

		role, err := m.teamRepo.GetTeamRole(c.Context(), *obj.TeamID, username)
		if err != nil || role != "team_lead" {
			return teamForbidden(c)
		}
		return c.Next()
	}
}

// RequireTeamLeadForKR checks that the caller is the team lead of the team
// that owns the objective the key result belongs to, identified by ":id".
func (m *TeamRoleMiddleware) RequireTeamLeadForKR() fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims, ok := c.Locals("claims").(map[string]interface{})
		if !ok || claims == nil {
			return teamForbidden(c)
		}
		if share.IsAdmin(claims) {
			return c.Next()
		}
		username := extractUsername(claims)
		if username == "" {
			return teamForbidden(c)
		}

		krID, err := uuid.Parse(c.Params("id"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error":   "invalid key result id",
			})
		}

		kr, err := m.krRepo.FindByID(c.Context(), krID)
		if err != nil || kr == nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"success": false,
				"error":   "key result not found",
			})
		}

		obj, err := m.objectiveRepo.FindByID(c.Context(), kr.ObjectiveID)
		if err != nil || obj == nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"success": false,
				"error":   "objective not found",
			})
		}

		if obj.TeamID == nil {
			return teamForbidden(c)
		}

		role, err := m.teamRepo.GetTeamRole(c.Context(), *obj.TeamID, username)
		if err != nil || role != "team_lead" {
			return teamForbidden(c)
		}
		return c.Next()
	}
}

// RequireAssigneeForCheckin checks that the caller is either the team lead of
// the team owning the KR, or a direct assignee of that KR.
func (m *TeamRoleMiddleware) RequireAssigneeForCheckin() fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims, ok := c.Locals("claims").(map[string]interface{})
		if !ok || claims == nil {
			return teamForbidden(c)
		}
		if share.IsAdmin(claims) {
			return c.Next()
		}
		username := extractUsername(claims)
		if username == "" {
			return teamForbidden(c)
		}

		krID, err := uuid.Parse(c.Params("id"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"success": false,
				"error":   "invalid key result id",
			})
		}

		// Team lead of the owning team can also submit a check-in.
		kr, err := m.krRepo.FindByID(c.Context(), krID)
		if err == nil && kr != nil {
			obj, objErr := m.objectiveRepo.FindByID(c.Context(), kr.ObjectiveID)
			if objErr == nil && obj != nil && obj.TeamID != nil {
				role, roleErr := m.teamRepo.GetTeamRole(c.Context(), *obj.TeamID, username)
				if roleErr == nil && role == "team_lead" {
					return c.Next()
				}
			}
		}

		// Check direct assignee.
		assigned, err := m.krAssigneeRepo.IsAssigned(c.Context(), krID, username)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"success": false,
				"error":   "failed to verify assignment",
			})
		}
		if !assigned {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"success": false,
				"error":   "not assigned to this key result",
			})
		}
		return c.Next()
	}
}
