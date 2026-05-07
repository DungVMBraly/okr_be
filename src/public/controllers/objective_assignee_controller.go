package controllers

import (
	"strings"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/BralyVN/optima-enduser-backend-core/port"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type ObjectiveAssigneeController struct {
	repo    port.IObjectiveAssigneeRepository
	objRepo port.IObjectiveRepository
}

func NewObjectiveAssigneeController(repo port.IObjectiveAssigneeRepository, objRepo port.IObjectiveRepository) *ObjectiveAssigneeController {
	return &ObjectiveAssigneeController{repo: repo, objRepo: objRepo}
}

// Add POST /api/v1/objectives/:id/assignees
func (ctrl *ObjectiveAssigneeController) Add(c *fiber.Ctx) error {
	objectiveID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid objective id")
	}

	if _, err := ctrl.objRepo.FindByID(c.Context(), objectiveID); err != nil {
		return Error(c, 404, "objective not found")
	}

	var req struct {
		Username string `json:"username"`
	}
	if err := c.BodyParser(&req); err != nil {
		return Error(c, 400, "invalid request body")
	}
	if strings.TrimSpace(req.Username) == "" {
		return Error(c, 400, "username is required")
	}

	exists, err := ctrl.repo.ExistsByObjectiveAndUsername(c.Context(), objectiveID, req.Username)
	if err != nil {
		return Error(c, 500, err.Error())
	}
	if exists {
		return Error(c, 409, "assignee already exists on this objective")
	}

	claims, _ := c.Locals("claims").(map[string]interface{})
	createdBy, _ := claims["preferred_username"].(string)

	assignee := &entities.ObjectiveAssignee{
		ObjectiveID: objectiveID,
		Username:    strings.TrimSpace(req.Username),
		CreatedBy:   createdBy,
	}
	if err := ctrl.repo.Add(c.Context(), assignee); err != nil {
		return Error(c, 500, err.Error())
	}
	return Success201(c, assignee)
}

// List GET /api/v1/objectives/:id/assignees
func (ctrl *ObjectiveAssigneeController) List(c *fiber.Ctx) error {
	objectiveID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid objective id")
	}

	assignees, err := ctrl.repo.FindByObjective(c.Context(), objectiveID)
	if err != nil {
		return Error(c, 500, err.Error())
	}
	return Success(c, assignees)
}

// Remove DELETE /api/v1/objectives/:id/assignees/:assigneeId
func (ctrl *ObjectiveAssigneeController) Remove(c *fiber.Ctx) error {
	objectiveID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid objective id")
	}

	assigneeID, err := uuid.Parse(c.Params("assigneeId"))
	if err != nil {
		return Error(c, 400, "invalid assignee id")
	}

	assignee, err := ctrl.repo.FindByID(c.Context(), assigneeID)
	if err != nil {
		return Error(c, 404, "assignee not found")
	}
	if assignee.ObjectiveID != objectiveID {
		return Error(c, 404, "assignee not found")
	}

	if err := ctrl.repo.SoftDelete(c.Context(), assigneeID); err != nil {
		return Error(c, 500, err.Error())
	}
	return Success(c, fiber.Map{"deleted": true})
}
