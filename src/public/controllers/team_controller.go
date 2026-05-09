package controllers

import (
	"errors"
	"math"
	"strings"
	"time"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/BralyVN/optima-enduser-backend-core/port"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TeamController struct {
	repo        port.ITeamRepository
	checkinRepo port.ICheckinRepository
	memberRepo  port.ITeamMemberRepository
}

func NewTeamController(repo port.ITeamRepository, checkinRepo port.ICheckinRepository, memberRepo port.ITeamMemberRepository) *TeamController {
	return &TeamController{repo: repo, checkinRepo: checkinRepo, memberRepo: memberRepo}
}

type createTeamRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

type updateTeamRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

// @Summary List teams
// @Tags teams
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20)
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/teams [get]
func (tc *TeamController) List(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	} else if pageSize > 100 { // P9: clamp to 100, not reset to 20
		pageSize = 100
	}

	teams, total, err := tc.repo.FindAll(c.Context(), page, pageSize)
	if err != nil {
		return Error(c, 500, "failed to list teams")
	}
	return SuccessWithPagination(c, teams, total, page, pageSize)
}

// @Summary Create team
// @Tags teams
// @Accept json
// @Produce json
// @Param body body createTeamRequest true "Team data"
// @Success 201 {object} map[string]interface{}
// @Router /api/v1/teams [post]
func (tc *TeamController) Create(c *fiber.Ctx) error {
	var req createTeamRequest
	if err := c.BodyParser(&req); err != nil {
		return Error(c, 400, "invalid request body")
	}

	// D3: trim whitespace before validation
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return Error(c, 400, "name is required")
	}
	// P10: enforce DB column limit at application layer
	if len(req.Name) > 255 {
		return Error(c, 400, "name must be 255 characters or fewer")
	}

	// P5: guard against empty username (misconfigured middleware)
	username := usernameFromCtx(c)
	if username == "" {
		return Error(c, 401, "unable to identify authenticated user")
	}

	exists, err := tc.repo.ExistsByName(c.Context(), req.Name, nil)
	if err != nil {
		return Error(c, 500, "failed to check team name")
	}
	if exists {
		return Error(c, 409, "team name already exists")
	}

	team := &entities.Team{
		ID:          uuid.New(),
		Name:        req.Name,
		Description: req.Description,
		CreatedBy:   username,
		UpdatedBy:   username,
	}

	if err := tc.repo.Create(c.Context(), team); err != nil {
		return Error(c, 500, "failed to create team")
	}
	// D1: use Success201 helper
	return Success201(c, team)
}

// @Summary Get team by ID
// @Tags teams
// @Produce json
// @Param id path string true "Team ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/teams/{id} [get]
func (tc *TeamController) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid team id")
	}

	team, err := tc.repo.FindByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "team not found")
		}
		return Error(c, 500, "failed to get team")
	}
	return Success(c, team)
}

// @Summary Update team
// @Tags teams
// @Accept json
// @Produce json
// @Param id path string true "Team ID"
// @Param body body updateTeamRequest true "Team data"
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/teams/{id} [put]
func (tc *TeamController) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid team id")
	}

	var req updateTeamRequest
	if err := c.BodyParser(&req); err != nil {
		return Error(c, 400, "invalid request body")
	}

	// P5: guard against empty username
	username := usernameFromCtx(c)
	if username == "" {
		return Error(c, 401, "unable to identify authenticated user")
	}

	existing, err := tc.repo.FindByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "team not found")
		}
		return Error(c, 500, "failed to get team")
	}

	if req.Name != nil {
		// D3: trim whitespace
		trimmed := strings.TrimSpace(*req.Name)
		if trimmed == "" {
			return Error(c, 400, "name must not be empty")
		}
		// P10: enforce length
		if len(trimmed) > 255 {
			return Error(c, 400, "name must be 255 characters or fewer")
		}
		if trimmed != existing.Name {
			exists, err := tc.repo.ExistsByName(c.Context(), trimmed, &id)
			if err != nil {
				return Error(c, 500, "failed to check team name")
			}
			if exists {
				return Error(c, 409, "team name already exists")
			}
			existing.Name = trimmed
		}
	}
	if req.Description != nil {
		existing.Description = req.Description
	}
	existing.UpdatedBy = username

	if err := tc.repo.Update(c.Context(), existing); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "team not found or already deleted")
		}
		return Error(c, 500, "failed to update team")
	}

	// P4: re-fetch to get DB-populated updated_at
	refreshed, err := tc.repo.FindByID(c.Context(), id)
	if err != nil {
		return Success(c, existing) // fallback: return in-memory state
	}
	return Success(c, refreshed)
}

// @Summary Delete team
// @Tags teams
// @Produce json
// @Param id path string true "Team ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/teams/{id} [delete]
func (tc *TeamController) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid team id")
	}

	_, err = tc.repo.FindByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "team not found")
		}
		return Error(c, 500, "failed to get team")
	}

	if err := tc.repo.Delete(c.Context(), id); err != nil {
		return Error(c, 500, "failed to delete team")
	}
	return Success(c, fiber.Map{"message": "team deleted"})
}

// GetCheckinCadence GET /api/v1/teams/:id/check-in-cadence
func (tc *TeamController) GetCheckinCadence(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid team id")
	}
	cycleIDStr := c.Query("cycle_id")
	cycleID, err := uuid.Parse(cycleIDStr)
	if err != nil {
		return Error(c, 400, "invalid cycle_id")
	}
	_, weekNumber := time.Now().ISOWeek()
	done, err := tc.checkinRepo.GetTeamCheckinDone(c.Context(), id, cycleID, weekNumber)
	if err != nil {
		return Error(c, 500, "failed to get checkin cadence")
	}
	total, err := tc.memberRepo.CountByTeam(c.Context(), id)
	if err != nil {
		return Error(c, 500, "failed to count team members")
	}
	var rate float64
	if total > 0 {
		rate = math.Round(float64(done)/float64(total)*100*10) / 10
	}
	return Success(c, fiber.Map{
		"checkin_rate_this_week": rate,
		"checkin_done":           done,
		"checkin_total":          total,
	})
}

func usernameFromCtx(c *fiber.Ctx) string {
	claims, _ := c.Locals("claims").(map[string]interface{})
	username, _ := claims["username"].(string)
	return username
}
