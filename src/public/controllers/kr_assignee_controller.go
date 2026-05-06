package controllers

import (
	"strings"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/BralyVN/optima-enduser-backend-core/port"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type KRAssigneeController struct {
	repo   port.IKRAssigneeRepository
	krRepo port.IKeyResultRepository
}

func NewKRAssigneeController(repo port.IKRAssigneeRepository, krRepo port.IKeyResultRepository) *KRAssigneeController {
	return &KRAssigneeController{repo: repo, krRepo: krRepo}
}

// Add POST /api/v1/key-results/:id/assignees
func (ctrl *KRAssigneeController) Add(c *fiber.Ctx) error {
	krID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid key result id")
	}

	if _, err := ctrl.krRepo.FindByID(c.Context(), krID); err != nil {
		return Error(c, 404, "key result not found")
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

	exists, err := ctrl.repo.ExistsByKRAndUsername(c.Context(), krID, req.Username)
	if err != nil {
		return Error(c, 500, err.Error())
	}
	if exists {
		return Error(c, 409, "assignee already exists on this key result")
	}

	claims, _ := c.Locals("claims").(map[string]interface{})
	createdBy, _ := claims["preferred_username"].(string)

	assignee := &entities.KRAssignee{
		KrID:      krID,
		Username:  strings.TrimSpace(req.Username),
		CreatedBy: createdBy,
	}
	if err := ctrl.repo.Add(c.Context(), assignee); err != nil {
		return Error(c, 500, err.Error())
	}
	return Success201(c, assignee)
}

// List GET /api/v1/key-results/:id/assignees
func (ctrl *KRAssigneeController) List(c *fiber.Ctx) error {
	krID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid key result id")
	}

	assignees, err := ctrl.repo.FindByKR(c.Context(), krID)
	if err != nil {
		return Error(c, 500, err.Error())
	}
	return Success(c, assignees)
}

// Remove DELETE /api/v1/key-results/:id/assignees/:assigneeId
func (ctrl *KRAssigneeController) Remove(c *fiber.Ctx) error {
	krID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid key result id")
	}

	assigneeID, err := uuid.Parse(c.Params("assigneeId"))
	if err != nil {
		return Error(c, 400, "invalid assignee id")
	}

	assignee, err := ctrl.repo.FindByID(c.Context(), assigneeID)
	if err != nil {
		return Error(c, 404, "assignee not found")
	}
	if assignee.KrID != krID {
		return Error(c, 404, "assignee not found")
	}

	if err := ctrl.repo.SoftDelete(c.Context(), assigneeID); err != nil {
		return Error(c, 500, err.Error())
	}
	return Success(c, fiber.Map{"deleted": true})
}
