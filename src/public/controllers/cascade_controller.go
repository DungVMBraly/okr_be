package controllers

import (
	"github.com/BralyVN/optima-enduser-backend-core/port"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/BralyVN/optima-enduser-backend-core/entities"
)

type CascadeController struct {
	cascadeRepo   port.ICascadeRepository
	objectiveRepo port.IObjectiveRepository
	krRepo        port.IKeyResultRepository
}

func NewCascadeController(
	cascadeRepo port.ICascadeRepository,
	objectiveRepo port.IObjectiveRepository,
	krRepo port.IKeyResultRepository,
) *CascadeController {
	return &CascadeController{cascadeRepo: cascadeRepo, objectiveRepo: objectiveRepo, krRepo: krRepo}
}

// Create POST /api/v1/objectives/:teamObjId/cascade-links
func (ctrl *CascadeController) Create(c *fiber.Ctx) error {
	teamObjID, err := uuid.Parse(c.Params("teamObjId"))
	if err != nil {
		return Error(c, 400, "invalid team objective id")
	}

	teamObj, err := ctrl.objectiveRepo.FindByID(c.Context(), teamObjID)
	if err != nil {
		return Error(c, 404, "team objective not found")
	}
	if teamObj.ObjectiveType != "team" {
		return Error(c, 400, "target objective is not a team objective")
	}

	var req struct {
		CompanyKRID string `json:"company_kr_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return Error(c, 400, "invalid request body")
	}
	companyKRID, err := uuid.Parse(req.CompanyKRID)
	if err != nil {
		return Error(c, 400, "invalid company_kr_id")
	}

	// Validate KR exists and belongs to a company objective in the same cycle
	kr, err := ctrl.krRepo.FindByID(c.Context(), companyKRID)
	if err != nil {
		return Error(c, 404, "company key result not found")
	}

	companyObj, err := ctrl.objectiveRepo.FindByID(c.Context(), kr.ObjectiveID)
	if err != nil {
		return Error(c, 404, "company objective not found")
	}
	if companyObj.ObjectiveType != "company" {
		return Error(c, 400, "key result does not belong to a company objective")
	}
	if companyObj.CycleID != teamObj.CycleID {
		return Error(c, 400, "objectives must be in the same cycle")
	}

	exists, err := ctrl.cascadeRepo.ExistsByPair(c.Context(), teamObjID, companyKRID)
	if err != nil {
		return Error(c, 500, err.Error())
	}
	if exists {
		return Error(c, 409, "cascade link already exists")
	}

	claims, _ := c.Locals("claims").(map[string]interface{})
	createdBy, _ := claims["preferred_username"].(string)

	link := &entities.CascadeLink{
		TeamObjectiveID: teamObjID,
		CompanyKRID:     companyKRID,
		CreatedBy:       createdBy,
	}
	if err := ctrl.cascadeRepo.Create(c.Context(), link); err != nil {
		return Error(c, 500, err.Error())
	}
	return Success201(c, link)
}

// List GET /api/v1/objectives/:teamObjId/cascade-links[?direction=down]
func (ctrl *CascadeController) List(c *fiber.Ctx) error {
	objID, err := uuid.Parse(c.Params("teamObjId"))
	if err != nil {
		return Error(c, 400, "invalid objective id")
	}

	direction := c.Query("direction")
	var links interface{}
	if direction == "down" {
		links, err = ctrl.cascadeRepo.FindByCompanyObjective(c.Context(), objID)
	} else {
		links, err = ctrl.cascadeRepo.FindByTeamObjective(c.Context(), objID)
	}
	if err != nil {
		return Error(c, 500, err.Error())
	}
	return Success(c, links)
}

// GetCommittedObjectivesByKR GET /api/v1/key-results/:id/cascade-committed
func (ctrl *CascadeController) GetCommittedObjectivesByKR(c *fiber.Ctx) error {
	krID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid key result id")
	}
	result, err := ctrl.cascadeRepo.FindCommittedObjectivesByKRID(c.Context(), krID)
	if err != nil {
		return Error(c, 500, err.Error())
	}
	return Success(c, result)
}

// Delete DELETE /api/v1/objectives/:teamObjId/cascade-links/:linkId
func (ctrl *CascadeController) Delete(c *fiber.Ctx) error {
	teamObjID, err := uuid.Parse(c.Params("teamObjId"))
	if err != nil {
		return Error(c, 400, "invalid team objective id")
	}

	linkID, err := uuid.Parse(c.Params("linkId"))
	if err != nil {
		return Error(c, 400, "invalid link id")
	}

	count, err := ctrl.cascadeRepo.CountByTeamObjective(c.Context(), teamObjID)
	if err != nil {
		return Error(c, 500, err.Error())
	}
	if count <= 1 {
		return Error(c, 409, "Team Objective must have at least one Company KR link")
	}

	if err := ctrl.cascadeRepo.Delete(c.Context(), linkID); err != nil {
		return Error(c, 500, err.Error())
	}
	return Success(c, fiber.Map{"deleted": true})
}
