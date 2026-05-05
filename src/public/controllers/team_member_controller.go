package controllers

import (
	"errors"
	"strings"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/BralyVN/optima-enduser-backend-core/port"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TeamMemberController struct {
	teamRepo   port.ITeamRepository
	memberRepo port.ITeamMemberRepository
}

func NewTeamMemberController(
	teamRepo port.ITeamRepository,
	memberRepo port.ITeamMemberRepository,
) *TeamMemberController {
	return &TeamMemberController{teamRepo: teamRepo, memberRepo: memberRepo}
}

type addMemberRequest struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Role        string `json:"role"`
}

// @Summary List team members
// @Tags team-members
// @Produce json
// @Param teamId path string true "Team ID"
// @Param page query int false "Page" default(1)
// @Param page_size query int false "Page size" default(20)
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/teams/{teamId}/members [get]
func (tc *TeamMemberController) List(c *fiber.Ctx) error {
	teamID, err := uuid.Parse(c.Params("teamId"))
	if err != nil {
		return Error(c, 400, "invalid team id")
	}

	if _, err := tc.teamRepo.FindByID(c.Context(), teamID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "team not found")
		}
		return Error(c, 500, "failed to find team")
	}

	page := c.QueryInt("page", 1)
	pageSize := c.QueryInt("page_size", 20)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	} else if pageSize > 100 {
		pageSize = 100
	}

	members, total, err := tc.memberRepo.FindAllByTeam(c.Context(), teamID, page, pageSize)
	if err != nil {
		return Error(c, 500, "failed to list members")
	}
	return SuccessWithPagination(c, members, total, page, pageSize)
}

// @Summary Add member to team
// @Tags team-members
// @Accept json
// @Produce json
// @Param teamId path string true "Team ID"
// @Param body body addMemberRequest true "Member data"
// @Success 201 {object} map[string]interface{}
// @Router /api/v1/teams/{teamId}/members [post]
func (tc *TeamMemberController) Add(c *fiber.Ctx) error {
	teamID, err := uuid.Parse(c.Params("teamId"))
	if err != nil {
		return Error(c, 400, "invalid team id")
	}

	username := usernameFromCtx(c)
	if username == "" {
		return Error(c, 401, "unable to identify authenticated user")
	}

	var req addMemberRequest
	if err := c.BodyParser(&req); err != nil {
		return Error(c, 400, "invalid request body")
	}

	req.Username = strings.TrimSpace(req.Username)
	req.DisplayName = strings.TrimSpace(req.DisplayName)
	req.Role = strings.TrimSpace(req.Role)

	if req.Username == "" {
		return Error(c, 400, "username is required")
	}
	if !entities.ValidMemberRoles[req.Role] {
		return Error(c, 400, "role must be 'team_lead' or 'employee'")
	}

	if _, err := tc.teamRepo.FindByID(c.Context(), teamID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "team not found")
		}
		return Error(c, 500, "failed to find team")
	}

	exists, err := tc.memberRepo.ExistsByTeamAndUsername(c.Context(), teamID, req.Username)
	if err != nil {
		return Error(c, 500, "failed to check membership")
	}
	if exists {
		return Error(c, 409, "user is already a member of this team")
	}

	member := &entities.TeamMember{
		ID:          uuid.New(),
		TeamID:      teamID,
		Username:    req.Username,
		DisplayName: req.DisplayName,
		Role:        req.Role,
		CreatedBy:   username,
		UpdatedBy:   username,
	}

	if err := tc.memberRepo.Add(c.Context(), member); err != nil {
		if strings.Contains(err.Error(), "unique") || strings.Contains(err.Error(), "duplicate") {
			return Error(c, 409, "user is already a member of this team")
		}
		return Error(c, 500, "failed to add member")
	}
	return Success201(c, member)
}

// @Summary Remove member from team
// @Tags team-members
// @Produce json
// @Param teamId path string true "Team ID"
// @Param memberId path string true "Member ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/v1/teams/{teamId}/members/{memberId} [delete]
func (tc *TeamMemberController) Remove(c *fiber.Ctx) error {
	teamID, err := uuid.Parse(c.Params("teamId"))
	if err != nil {
		return Error(c, 400, "invalid team id")
	}

	memberID, err := uuid.Parse(c.Params("memberId"))
	if err != nil {
		return Error(c, 400, "invalid member id")
	}

	member, err := tc.memberRepo.FindByID(c.Context(), memberID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "member not found")
		}
		return Error(c, 500, "failed to find member")
	}
	if member.TeamID != teamID {
		return Error(c, 404, "member not found")
	}

	if err := tc.memberRepo.SoftDelete(c.Context(), memberID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "member not found")
		}
		return Error(c, 500, "failed to remove member")
	}
	return Success(c, fiber.Map{"message": "member removed"})
}
