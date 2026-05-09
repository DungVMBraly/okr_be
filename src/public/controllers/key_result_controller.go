package controllers

import (
	"errors"
	"strings"
	"time"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/BralyVN/optima-enduser-backend-core/port"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type KeyResultController struct {
	krRepo        port.IKeyResultRepository
	objectiveRepo port.IObjectiveRepository
	cycleRepo     port.IOKRCycleRepository
	auditRepo     port.IAuditLogRepository
}

func NewKeyResultController(
	krRepo port.IKeyResultRepository,
	objectiveRepo port.IObjectiveRepository,
	cycleRepo port.IOKRCycleRepository,
	auditRepo port.IAuditLogRepository,
) *KeyResultController {
	return &KeyResultController{krRepo: krRepo, objectiveRepo: objectiveRepo, cycleRepo: cycleRepo, auditRepo: auditRepo}
}

// Create POST /api/v1/objectives/:id/key-results
func (ctrl *KeyResultController) Create(c *fiber.Ctx) error {
	objectiveID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid objective id")
	}

	objective, err := ctrl.objectiveRepo.FindByID(c.Context(), objectiveID)
	if err != nil {
		return Error(c, 404, "objective not found")
	}

	cycle, err := ctrl.cycleRepo.FindByID(c.Context(), objective.CycleID)
	if err != nil {
		return Error(c, 404, "cycle not found")
	}
	if cycle.Status != entities.CycleStatusActive {
		return Error(c, 409, "Cycle is not active")
	}

	var req struct {
		Title         string   `json:"title"`
		Description   string   `json:"description"`
		OwnerUsername string   `json:"owner_username"`
		TargetValue   *float64 `json:"target_value"`
		Unit          string   `json:"unit"`
		Baseline      float64  `json:"baseline"`
		Direction     string   `json:"direction"`
	}
	if err := c.BodyParser(&req); err != nil {
		return Error(c, 400, "invalid request body")
	}
	if strings.TrimSpace(req.Title) == "" {
		return Error(c, 400, "title is required")
	}

	claims, _ := c.Locals("claims").(map[string]interface{})
	username, _ := claims["preferred_username"].(string)

	direction := req.Direction
	if direction == "" {
		direction = "increase"
	}

	kr := &entities.KeyResult{
		ObjectiveID:   objectiveID,
		Title:         strings.TrimSpace(req.Title),
		Description:   strings.TrimSpace(req.Description),
		OwnerUsername: strings.TrimSpace(req.OwnerUsername),
		TargetValue:   req.TargetValue,
		Unit:          strings.TrimSpace(req.Unit),
		Baseline:      req.Baseline,
		Direction:     direction,
		CreatedBy:     username,
	}
	if err := ctrl.krRepo.Create(c.Context(), kr); err != nil {
		return Error(c, 500, err.Error())
	}
	_ = ctrl.auditRepo.Create(c.Context(), &entities.AuditLog{
		EntityType: "key_result",
		EntityID:   kr.ID,
		Actor:      username,
		Action:     "create",
		NewValue:   kr.Title,
		CreatedBy:  username,
	})
	return Success201(c, kr)
}

// List GET /api/v1/objectives/:id/key-results
func (ctrl *KeyResultController) List(c *fiber.Ctx) error {
	objectiveID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid objective id")
	}

	krs, err := ctrl.krRepo.FindByObjective(c.Context(), objectiveID)
	if err != nil {
		return Error(c, 500, err.Error())
	}

	if len(krs) > 0 {
		ids := make([]uuid.UUID, len(krs))
		for i, kr := range krs {
			ids[i] = kr.ID
		}
		latestMap, _ := ctrl.krRepo.GetLatestCheckinBatch(c.Context(), ids)
		hasCheckinMap, _ := ctrl.krRepo.HasAnyCheckinBatch(c.Context(), ids)
		for _, kr := range krs {
			if ci, ok := latestMap[kr.ID]; ok {
				kr.CurrentProgress = ci.Progress
				kr.LatestActualValue = ci.ActualValue
			}
			kr.NoProgress = kr.CurrentProgress == 0
			kr.NoCheckin = !hasCheckinMap[kr.ID]
		}
		assigneesMap, _ := ctrl.krRepo.GetAssigneesBatch(c.Context(), ids)
		for _, kr := range krs {
			if a, ok := assigneesMap[kr.ID]; ok {
				kr.Assignees = a
			} else {
				kr.Assignees = []string{}
			}
		}
		// Populate last-week progress
		if len(krs) > 0 {
			obj, objErr := ctrl.objectiveRepo.FindByID(c.Context(), krs[0].ObjectiveID)
			if objErr == nil {
				_, currentWeek := time.Now().ISOWeek()
				lastWeek := currentWeek - 1
				if lastWeek < 1 {
					lastWeek = 52
				}
				lastWeekMap, _ := ctrl.krRepo.GetLastWeekCheckinBatch(c.Context(), ids, obj.CycleID, lastWeek)
				for _, kr := range krs {
					if ci, ok := lastWeekMap[kr.ID]; ok {
						p := ci.Progress
						kr.LastWeekProgress = &p
						kr.LastWeekActualValue = ci.ActualValue
					}
				}
			}
		}
	}

	return Success(c, krs)
}

// GetByID GET /api/v1/key-results/:id
func (ctrl *KeyResultController) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid id")
	}
	kr, err := ctrl.krRepo.FindByID(c.Context(), id)
	if err != nil {
		return Error(c, 404, "key result not found")
	}

	latestMap, _ := ctrl.krRepo.GetLatestCheckinBatch(c.Context(), []uuid.UUID{id})
	hasCheckinMap, _ := ctrl.krRepo.HasAnyCheckinBatch(c.Context(), []uuid.UUID{id})
	if ci, ok := latestMap[id]; ok {
		kr.CurrentProgress = ci.Progress
		kr.LatestActualValue = ci.ActualValue
	}
	kr.NoProgress = kr.CurrentProgress == 0
	kr.NoCheckin = !hasCheckinMap[id]

	return Success(c, kr)
}

// Update PUT /api/v1/key-results/:id
func (ctrl *KeyResultController) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid id")
	}

	kr, err := ctrl.krRepo.FindByID(c.Context(), id)
	if err != nil {
		return Error(c, 404, "key result not found")
	}

	objective, err := ctrl.objectiveRepo.FindByID(c.Context(), kr.ObjectiveID)
	if err != nil {
		return Error(c, 404, "objective not found")
	}

	cycle, err := ctrl.cycleRepo.FindByID(c.Context(), objective.CycleID)
	if err != nil {
		return Error(c, 404, "cycle not found")
	}
	if !cycle.CanEditOKR() {
		return Error(c, 409, "Cycle does not allow editing OKRs")
	}

	var req struct {
		Title         string   `json:"title"`
		Description   string   `json:"description"`
		OwnerUsername string   `json:"owner_username"`
		TargetValue   *float64 `json:"target_value"`
		Unit          string   `json:"unit"`
		Baseline      float64  `json:"baseline"`
		Direction     string   `json:"direction"`
	}
	if err := c.BodyParser(&req); err != nil {
		return Error(c, 400, "invalid request body")
	}
	if strings.TrimSpace(req.Title) == "" {
		return Error(c, 400, "title is required")
	}

	claims, _ := c.Locals("claims").(map[string]interface{})
	username, _ := claims["preferred_username"].(string)

	kr.Title = strings.TrimSpace(req.Title)
	kr.Description = strings.TrimSpace(req.Description)
	kr.OwnerUsername = strings.TrimSpace(req.OwnerUsername)
	kr.TargetValue = req.TargetValue
	kr.Unit = strings.TrimSpace(req.Unit)
	kr.Baseline = req.Baseline
	kr.Direction = req.Direction
	kr.UpdatedBy = username

	if err := ctrl.krRepo.Update(c.Context(), kr); err != nil {
		return Error(c, 500, err.Error())
	}
	_ = ctrl.auditRepo.Create(c.Context(), &entities.AuditLog{
		EntityType: "key_result",
		EntityID:   id,
		Actor:      username,
		Action:     "update",
		NewValue:   kr.Title,
		CreatedBy:  username,
	})
	return Success(c, kr)
}

// CancelKR POST /api/v1/key-results/:id/cancel
func (ctrl *KeyResultController) CancelKR(c *fiber.Ctx) error {
	claims, _ := c.Locals("claims").(map[string]interface{})
	username, _ := claims["username"].(string)
	if username == "" {
		username, _ = claims["preferred_username"].(string)
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid id")
	}

	var req struct {
		Reason string `json:"reason"`
	}
	// reason is optional for KR
	_ = c.BodyParser(&req)

	kr, err := ctrl.krRepo.FindByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "key result not found")
		}
		return Error(c, 500, "failed to fetch key result")
	}

	objective, err := ctrl.objectiveRepo.FindByID(c.Context(), kr.ObjectiveID)
	if err != nil {
		return Error(c, 404, "objective not found")
	}

	cycle, err := ctrl.cycleRepo.FindByID(c.Context(), objective.CycleID)
	if err != nil {
		return Error(c, 404, "cycle not found")
	}
	if cycle.Status != entities.CycleStatusReviewing {
		return Error(c, 409, "cancellation only allowed during cycle review")
	}
	if kr.Status == entities.KeyResultStatusCancelled {
		return Error(c, 409, "already cancelled")
	}

	if err := ctrl.krRepo.CancelKeyResult(c.Context(), id, username, req.Reason); err != nil {
		return Error(c, 500, "failed to cancel key result")
	}
	_ = ctrl.auditRepo.Create(c.Context(), &entities.AuditLog{
		EntityType: "key_result",
		EntityID:   id,
		Actor:      username,
		Action:     "cancelled",
		Reason:     req.Reason,
		OldValue:   kr.Title,
		CreatedBy:  username,
	})

	updated, err := ctrl.krRepo.FindByID(c.Context(), id)
	if err != nil {
		return Error(c, 500, "failed to reload key result")
	}
	return Success(c, updated)
}

// Delete DELETE /api/v1/key-results/:id
func (ctrl *KeyResultController) Delete(c *fiber.Ctx) error {
	claims, _ := c.Locals("claims").(map[string]interface{})
	username, _ := claims["preferred_username"].(string)

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid id")
	}

	kr, err := ctrl.krRepo.FindByID(c.Context(), id)
	if err != nil {
		return Error(c, 404, "key result not found")
	}

	objective, err := ctrl.objectiveRepo.FindByID(c.Context(), kr.ObjectiveID)
	if err != nil {
		return Error(c, 404, "objective not found")
	}

	cycle, err := ctrl.cycleRepo.FindByID(c.Context(), objective.CycleID)
	if err != nil {
		return Error(c, 404, "cycle not found")
	}
	if !cycle.CanDeleteOKR() {
		return Error(c, 409, "Cycle does not allow deleting OKRs")
	}

	if err := ctrl.krRepo.Delete(c.Context(), id); err != nil {
		return Error(c, 500, err.Error())
	}
	_ = ctrl.auditRepo.Create(c.Context(), &entities.AuditLog{
		EntityType: "key_result",
		EntityID:   id,
		Actor:      username,
		Action:     "delete",
		OldValue:   kr.Title,
		CreatedBy:  username,
	})
	return Success(c, fiber.Map{"deleted": true})
}
