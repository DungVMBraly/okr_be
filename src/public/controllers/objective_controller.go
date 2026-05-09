package controllers

import (
	"errors"
	"time"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/BralyVN/optima-enduser-backend-core/port"
	"github.com/BralyVN/optima-enduser-backend-core/share"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ObjectiveController struct {
	objectiveRepo port.IObjectiveRepository
	cycleRepo     port.IOKRCycleRepository
	teamRepo      port.ITeamRepository
	auditRepo     port.IAuditLogRepository
}

func NewObjectiveController(
	objectiveRepo port.IObjectiveRepository,
	cycleRepo port.IOKRCycleRepository,
	teamRepo port.ITeamRepository,
	auditRepo port.IAuditLogRepository,
) *ObjectiveController {
	return &ObjectiveController{
		objectiveRepo: objectiveRepo,
		cycleRepo:     cycleRepo,
		teamRepo:      teamRepo,
		auditRepo:     auditRepo,
	}
}

type createObjectiveRequest struct {
	CycleID       string  `json:"cycle_id"`
	Title         string  `json:"title"`
	Description   string  `json:"description"`
	OwnerUsername string  `json:"owner_username"`
	ObjectiveType string  `json:"objective_type"`
	TeamID        *string `json:"team_id"`
}

type updateObjectiveRequest struct {
	Title         *string `json:"title"`
	Description   *string `json:"description"`
	OwnerUsername *string `json:"owner_username"`
}

// Create godoc
// @Summary      Create objective
// @Tags         objectives
// @Accept       json
// @Produce      json
// @Param        body  body  createObjectiveRequest  true  "Objective data"
// @Success      201   {object}  entities.Objective
// @Router       /api/v1/objectives [post]
func (ctrl *ObjectiveController) Create(c *fiber.Ctx) error {
	claims, _ := c.Locals("claims").(map[string]interface{})
	username, _ := claims["username"].(string)
	if username == "" {
		return Error(c, 401, "unauthorized")
	}

	var req createObjectiveRequest
	if err := c.BodyParser(&req); err != nil {
		return Error(c, 400, "invalid request body")
	}
	if req.Title == "" {
		return Error(c, 400, "title is required")
	}
	if req.ObjectiveType != entities.ObjectiveTypeCompany && req.ObjectiveType != entities.ObjectiveTypeTeam {
		return Error(c, 400, "objective_type must be 'company' or 'team'")
	}
	if req.ObjectiveType == entities.ObjectiveTypeTeam && (req.TeamID == nil || *req.TeamID == "") {
		return Error(c, 400, "team_id is required for team objectives")
	}

	cycleID, err := uuid.Parse(req.CycleID)
	if err != nil {
		return Error(c, 400, "invalid cycle_id")
	}

	// Team-scoped check: only non-admin, non-leadership users must be team_lead of that team.
	if req.ObjectiveType == entities.ObjectiveTypeTeam && !share.IsAdmin(claims) && !share.IsLeadership(claims) {
		teamID, parseErr := uuid.Parse(*req.TeamID)
		if parseErr != nil {
			return Error(c, 400, "invalid team_id")
		}
		role, roleErr := ctrl.teamRepo.GetTeamRole(c.Context(), teamID, username)
		if roleErr != nil {
			return Error(c, 500, "failed to verify team role")
		}
		if role != "team_lead" {
			return Error(c, 403, "insufficient permissions")
		}
	}

	cycle, err := ctrl.cycleRepo.FindByID(c.Context(), cycleID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "cycle not found")
		}
		return Error(c, 500, "failed to load cycle")
	}
	if !cycle.CanEditOKR() {
		return Error(c, 409, "Cycle is not active")
	}

	obj := &entities.Objective{
		CycleID:       cycleID,
		ObjectiveType: req.ObjectiveType,
		Title:         req.Title,
		Description:   req.Description,
		OwnerUsername: req.OwnerUsername,
		Status:        entities.ObjectiveStatusActive,
		CreatedBy:     username,
	}
	if req.TeamID != nil && *req.TeamID != "" {
		teamID, err := uuid.Parse(*req.TeamID)
		if err != nil {
			return Error(c, 400, "invalid team_id")
		}
		obj.TeamID = &teamID
	}
	if err := ctrl.objectiveRepo.Create(c.Context(), obj); err != nil {
		return Error(c, 500, "failed to create objective")
	}
	_ = ctrl.auditRepo.Create(c.Context(), &entities.AuditLog{
		EntityType: "objective",
		EntityID:   obj.ID,
		Actor:      username,
		Action:     "create",
		NewValue:   obj.Title,
		CreatedBy:  username,
	})
	return Success201(c, obj)
}

// List godoc
// @Summary      List objectives by cycle
// @Tags         objectives
// @Produce      json
// @Param        cycle_id  query  string  true   "Cycle ID"
// @Param        type      query  string  false  "company or team"
// @Success      200  {array}  entities.Objective
// @Router       /api/v1/objectives [get]
func (ctrl *ObjectiveController) List(c *fiber.Ctx) error {
	cycleIDStr := c.Query("cycle_id")
	objType := c.Query("type")
	teamIDStr := c.Query("team_id")
	orphan := c.QueryBool("orphan", false)

	cycleID, err := uuid.Parse(cycleIDStr)
	if err != nil {
		return Error(c, 400, "invalid cycle_id")
	}

	var objs []*entities.Objective

	if orphan {
		if objType != entities.ObjectiveTypeTeam {
			return Error(c, 400, "orphan=true requires type=team")
		}
		objs, err = ctrl.objectiveRepo.FindOrphanTeamObjectives(c.Context(), cycleID)
		if err != nil {
			return Error(c, 500, "failed to list orphan objectives")
		}
		if objs == nil {
			objs = []*entities.Objective{}
		}
		return Success(c, objs)
	}

	var teamID *uuid.UUID
	if teamIDStr != "" {
		tid, err := uuid.Parse(teamIDStr)
		if err != nil {
			return Error(c, 400, "invalid team_id")
		}
		teamID = &tid
	}

	objs, err = ctrl.objectiveRepo.FindByCycle(c.Context(), cycleID, objType, teamID)
	if err != nil {
		return Error(c, 500, "failed to list objectives")
	}
	if objs == nil {
		objs = []*entities.Objective{}
	}

	if len(objs) > 0 {
		ids := make([]uuid.UUID, len(objs))
		for i, o := range objs {
			ids[i] = o.ID
		}
		progressMap, _ := ctrl.objectiveRepo.CalculateProgress(c.Context(), ids)
		for _, o := range objs {
			if p, ok := progressMap[o.ID]; ok {
				o.Progress = p
			}
		}
		if objType == entities.ObjectiveTypeTeam {
			linksMap, _ := ctrl.objectiveRepo.GetCascadeLinks(c.Context(), ids)
			for _, o := range objs {
				if links, ok := linksMap[o.ID]; ok {
					o.CompanyLinks = links
				} else {
					o.CompanyLinks = []entities.CompanyLinkSummary{}
				}
			}
		}
		aggMap, _ := ctrl.objectiveRepo.GetAggregateCounts(c.Context(), ids)
		for _, o := range objs {
			if counts, ok := aggMap[o.ID]; ok {
				o.KRCount = counts.KRCount
				o.TeamObjCount = counts.TeamObjCount
			}
		}

		// Populate checkin_done/total for team objectives
		if objType == entities.ObjectiveTypeTeam {
			_, weekNumber := time.Now().ISOWeek()
			checkinMap, _ := ctrl.objectiveRepo.GetCheckinCountBatch(c.Context(), ids, cycleID, weekNumber)
			for _, o := range objs {
				if counts, ok := checkinMap[o.ID]; ok {
					o.CheckinDone = counts[0]
					o.CheckinTotal = counts[1]
				}
			}
		}
	}

	return Success(c, objs)
}

// GetByID godoc
// @Summary      Get objective by ID
// @Tags         objectives
// @Produce      json
// @Param        id  path  string  true  "Objective ID"
// @Success      200  {object}  entities.Objective
// @Router       /api/v1/objectives/{id} [get]
func (ctrl *ObjectiveController) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid objective id")
	}

	obj, err := ctrl.objectiveRepo.FindByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "objective not found")
		}
		return Error(c, 500, "failed to fetch objective")
	}

	progressMap, _ := ctrl.objectiveRepo.CalculateProgress(c.Context(), []uuid.UUID{id})
	if p, ok := progressMap[id]; ok {
		obj.Progress = p
	}

	return Success(c, obj)
}

// Update godoc
// @Summary      Update objective
// @Tags         objectives
// @Accept       json
// @Produce      json
// @Param        id    path  string                  true  "Objective ID"
// @Param        body  body  updateObjectiveRequest  true  "Update data"
// @Success      200   {object}  entities.Objective
// @Router       /api/v1/objectives/{id} [put]
func (ctrl *ObjectiveController) Update(c *fiber.Ctx) error {
	claims, _ := c.Locals("claims").(map[string]interface{})
	username, _ := claims["username"].(string)
	if username == "" {
		return Error(c, 401, "unauthorized")
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid objective id")
	}

	obj, err := ctrl.objectiveRepo.FindByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "objective not found")
		}
		return Error(c, 500, "failed to fetch objective")
	}

	cycle, err := ctrl.cycleRepo.FindByID(c.Context(), obj.CycleID)
	if err != nil {
		return Error(c, 500, "failed to load cycle")
	}
	if !cycle.CanEditOKR() {
		return Error(c, 409, "Cycle cannot be edited in current status")
	}

	var req updateObjectiveRequest
	if err := c.BodyParser(&req); err != nil {
		return Error(c, 400, "invalid request body")
	}

	if req.Title != nil {
		obj.Title = *req.Title
	}
	if req.Description != nil {
		obj.Description = *req.Description
	}
	if req.OwnerUsername != nil {
		obj.OwnerUsername = *req.OwnerUsername
	}
	obj.UpdatedBy = username

	if err := ctrl.objectiveRepo.Update(c.Context(), obj); err != nil {
		return Error(c, 500, "failed to update objective")
	}
	_ = ctrl.auditRepo.Create(c.Context(), &entities.AuditLog{
		EntityType: "objective",
		EntityID:   id,
		Actor:      username,
		Action:     "update",
		NewValue:   obj.Title,
		CreatedBy:  username,
	})
	return Success(c, obj)
}

// CancelObjective godoc
// @Summary      Cancel an objective
// @Tags         objectives
// @Accept       json
// @Produce      json
// @Param        id    path  string  true  "Objective ID"
// @Success      200   {object}  entities.Objective
// @Router       /api/v1/objectives/{id}/cancel [post]
func (ctrl *ObjectiveController) CancelObjective(c *fiber.Ctx) error {
	claims, _ := c.Locals("claims").(map[string]interface{})
	username, _ := claims["username"].(string)
	if username == "" {
		return Error(c, 401, "unauthorized")
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid objective id")
	}

	var req struct {
		Reason string `json:"reason"`
	}
	if err := c.BodyParser(&req); err != nil {
		return Error(c, 400, "invalid request body")
	}
	if req.Reason == "" {
		return Error(c, 400, "reason is required")
	}

	obj, err := ctrl.objectiveRepo.FindByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "objective not found")
		}
		return Error(c, 500, "failed to fetch objective")
	}

	cycle, err := ctrl.cycleRepo.FindByID(c.Context(), obj.CycleID)
	if err != nil {
		return Error(c, 500, "failed to load cycle")
	}
	if cycle.Status != entities.CycleStatusReviewing {
		return Error(c, 409, "cancellation only allowed during cycle review")
	}
	if obj.Status == entities.ObjectiveStatusCancelled {
		return Error(c, 409, "already cancelled")
	}

	if err := ctrl.objectiveRepo.CancelObjective(c.Context(), id, username, req.Reason); err != nil {
		return Error(c, 500, "failed to cancel objective")
	}
	_ = ctrl.auditRepo.Create(c.Context(), &entities.AuditLog{
		EntityType: "objective",
		EntityID:   id,
		Actor:      username,
		Action:     "cancelled",
		Reason:     req.Reason,
		OldValue:   obj.Title,
		CreatedBy:  username,
	})

	updated, err := ctrl.objectiveRepo.FindByID(c.Context(), id)
	if err != nil {
		return Error(c, 500, "failed to reload objective")
	}
	return Success(c, updated)
}

// Delete godoc
// @Summary      Delete objective
// @Tags         objectives
// @Produce      json
// @Param        id  path  string  true  "Objective ID"
// @Success      200
// @Router       /api/v1/objectives/{id} [delete]
func (ctrl *ObjectiveController) Delete(c *fiber.Ctx) error {
	claims, _ := c.Locals("claims").(map[string]interface{})
	username, _ := claims["username"].(string)
	if username == "" {
		return Error(c, 401, "unauthorized")
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid objective id")
	}

	obj, err := ctrl.objectiveRepo.FindByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "objective not found")
		}
		return Error(c, 500, "failed to fetch objective")
	}

	cycle, err := ctrl.cycleRepo.FindByID(c.Context(), obj.CycleID)
	if err != nil {
		return Error(c, 500, "failed to load cycle")
	}
	if !cycle.CanDeleteOKR() {
		return Error(c, 409, "Cannot delete objective after cycle moves to reviewing")
	}

	if err := ctrl.objectiveRepo.Delete(c.Context(), id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "objective not found")
		}
		return Error(c, 500, "failed to delete objective")
	}
	_ = ctrl.auditRepo.Create(c.Context(), &entities.AuditLog{
		EntityType: "objective",
		EntityID:   id,
		Actor:      username,
		Action:     "delete",
		OldValue:   obj.Title,
		CreatedBy:  username,
	})
	return Success(c, fiber.Map{"deleted": true})
}
