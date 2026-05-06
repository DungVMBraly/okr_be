package controllers

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/BralyVN/optima-enduser-backend-core/port"
	"github.com/BralyVN/optima-enduser-backend-core/share/helper"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OKRCycleController struct {
	repo          port.IOKRCycleRepository
	auditRepo     port.IAuditLogRepository
	snapshotRepo  port.IFinalSnapshotRepository
	objectiveRepo port.IObjectiveRepository
	krRepo        port.IKeyResultRepository
	checkinRepo   port.ICheckinRepository
}

func NewOKRCycleController(
	repo port.IOKRCycleRepository,
	auditRepo port.IAuditLogRepository,
	snapshotRepo port.IFinalSnapshotRepository,
	objectiveRepo port.IObjectiveRepository,
	krRepo port.IKeyResultRepository,
	checkinRepo port.ICheckinRepository,
) *OKRCycleController {
	return &OKRCycleController{
		repo:          repo,
		auditRepo:     auditRepo,
		snapshotRepo:  snapshotRepo,
		objectiveRepo: objectiveRepo,
		krRepo:        krRepo,
		checkinRepo:   checkinRepo,
	}
}

type createCycleRequest struct {
	Name      string `json:"name"`
	Year      int    `json:"year"`
	Quarter   int    `json:"quarter"`
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
}

type updateCycleRequest struct {
	Name      *string `json:"name"`
	Year      *int    `json:"year"`
	Quarter   *int    `json:"quarter"`
	StartDate *string `json:"start_date"`
	EndDate   *string `json:"end_date"`
}

// Create godoc
// @Summary      Create OKR cycle
// @Tags         okr-cycles
// @Accept       json
// @Produce      json
// @Param        body  body  createCycleRequest  true  "Cycle data"
// @Success      201   {object}  entities.OKRCycle
// @Router       /api/v1/okr-cycles [post]
func (ctrl *OKRCycleController) Create(c *fiber.Ctx) error {
	claims, _ := c.Locals("claims").(map[string]interface{})
	username, _ := claims["username"].(string)
	if username == "" {
		return Error(c, 401, "unauthorized")
	}

	var req createCycleRequest
	if err := c.BodyParser(&req); err != nil {
		return Error(c, 400, "invalid request body")
	}
	if req.Name == "" {
		return Error(c, 400, "name is required")
	}
	if req.Quarter < 1 || req.Quarter > 4 {
		return Error(c, 400, "quarter must be between 1 and 4")
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return Error(c, 400, "invalid start_date format, use YYYY-MM-DD")
	}
	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return Error(c, 400, "invalid end_date format, use YYYY-MM-DD")
	}
	if !endDate.After(startDate) {
		return Error(c, 400, "end_date must be after start_date")
	}

	exists, err := ctrl.repo.ExistsByYearQuarter(c.Context(), req.Year, req.Quarter, nil)
	if err != nil {
		return Error(c, 500, "failed to check duplicate cycle")
	}
	if exists {
		return Error(c, 409, "cycle for this year and quarter already exists")
	}

	cycle := &entities.OKRCycle{
		Name:      req.Name,
		Year:      req.Year,
		Quarter:   req.Quarter,
		StartDate: startDate,
		EndDate:   endDate,
		Status:    entities.CycleStatusDraft,
		CreatedBy: username,
		UpdatedBy: username,
	}
	if err := ctrl.repo.Create(c.Context(), cycle); err != nil {
		return Error(c, 500, "failed to create cycle")
	}
	return Success201(c, cycle)
}

// List godoc
// @Summary      List OKR cycles
// @Tags         okr-cycles
// @Produce      json
// @Param        status  query  string  false  "Filter by status"
// @Success      200  {array}  entities.OKRCycle
// @Router       /api/v1/okr-cycles [get]
var validCycleStatuses = map[string]bool{
	entities.CycleStatusDraft:     true,
	entities.CycleStatusActive:    true,
	entities.CycleStatusReviewing: true,
	entities.CycleStatusClosed:    true,
	entities.CycleStatusCancelled: true,
}

func (ctrl *OKRCycleController) List(c *fiber.Ctx) error {
	statusFilter := c.Query("status")
	var (
		cycles []*entities.OKRCycle
		err    error
	)
	if statusFilter != "" {
		if !validCycleStatuses[statusFilter] {
			return Error(c, 400, "invalid status value")
		}
		cycles, err = ctrl.repo.FindByStatus(c.Context(), statusFilter)
	} else {
		cycles, err = ctrl.repo.FindAll(c.Context())
	}
	if err != nil {
		return Error(c, 500, "failed to fetch cycles")
	}
	if cycles == nil {
		cycles = []*entities.OKRCycle{}
	}
	return Success(c, cycles)
}

// GetByID godoc
// @Summary      Get OKR cycle by ID
// @Tags         okr-cycles
// @Produce      json
// @Param        id  path  string  true  "Cycle ID"
// @Success      200  {object}  entities.OKRCycle
// @Router       /api/v1/okr-cycles/{id} [get]
func (ctrl *OKRCycleController) GetByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid cycle id")
	}
	cycle, err := ctrl.repo.FindByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "cycle not found")
		}
		return Error(c, 500, "failed to fetch cycle")
	}
	return Success(c, cycle)
}

// Update godoc
// @Summary      Update OKR cycle
// @Tags         okr-cycles
// @Accept       json
// @Produce      json
// @Param        id    path  string              true  "Cycle ID"
// @Param        body  body  updateCycleRequest  true  "Update data"
// @Success      200   {object}  entities.OKRCycle
// @Router       /api/v1/okr-cycles/{id} [put]
func (ctrl *OKRCycleController) Update(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid cycle id")
	}
	claims, _ := c.Locals("claims").(map[string]interface{})
	username, _ := claims["username"].(string)
	if username == "" {
		return Error(c, 401, "unauthorized")
	}

	cycle, err := ctrl.repo.FindByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "cycle not found")
		}
		return Error(c, 500, "failed to fetch cycle")
	}
	if !entities.EditableStatuses[cycle.Status] {
		return Error(c, 409, "cycle cannot be modified in current status")
	}

	var req updateCycleRequest
	if err := c.BodyParser(&req); err != nil {
		return Error(c, 400, "invalid request body")
	}

	if req.Name != nil {
		cycle.Name = *req.Name
	}
	if req.Year != nil {
		cycle.Year = *req.Year
	}
	if req.Quarter != nil {
		if *req.Quarter < 1 || *req.Quarter > 4 {
			return Error(c, 400, "quarter must be between 1 and 4")
		}
		cycle.Quarter = *req.Quarter
	}
	if req.StartDate != nil {
		d, err := time.Parse("2006-01-02", *req.StartDate)
		if err != nil {
			return Error(c, 400, "invalid start_date format")
		}
		cycle.StartDate = d
	}
	if req.EndDate != nil {
		d, err := time.Parse("2006-01-02", *req.EndDate)
		if err != nil {
			return Error(c, 400, "invalid end_date format")
		}
		cycle.EndDate = d
	}
	// Only validate date ordering when at least one date is set (non-zero)
	if !cycle.StartDate.IsZero() && !cycle.EndDate.IsZero() && !cycle.EndDate.After(cycle.StartDate) {
		return Error(c, 400, "end_date must be after start_date")
	}

	exists, err := ctrl.repo.ExistsByYearQuarter(c.Context(), cycle.Year, cycle.Quarter, &id)
	if err != nil {
		return Error(c, 500, "failed to check duplicate")
	}
	if exists {
		return Error(c, 409, "cycle for this year and quarter already exists")
	}

	cycle.UpdatedBy = username
	if err := ctrl.repo.Update(c.Context(), cycle); err != nil {
		return Error(c, 500, "failed to update cycle")
	}
	return Success(c, cycle)
}

// Delete godoc
// @Summary      Delete OKR cycle
// @Tags         okr-cycles
// @Produce      json
// @Param        id  path  string  true  "Cycle ID"
// @Success      200
// @Router       /api/v1/okr-cycles/{id} [delete]
func (ctrl *OKRCycleController) Delete(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid cycle id")
	}
	if err := ctrl.repo.Delete(c.Context(), id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "cycle not found")
		}
		return Error(c, 500, "failed to delete cycle")
	}
	return Success(c, fiber.Map{"message": "cycle deleted"})
}

type transitionRequest struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

// Transition godoc
// @Summary      Transition OKR cycle state
// @Tags         okr-cycles
// @Accept       json
// @Produce      json
// @Param        id    path  string             true  "Cycle ID"
// @Param        body  body  transitionRequest  true  "Transition data"
// @Success      200   {object}  entities.OKRCycle
// @Router       /api/v1/okr-cycles/{id}/transition [post]
func (ctrl *OKRCycleController) Transition(c *fiber.Ctx) error {
	claims, _ := c.Locals("claims").(map[string]interface{})
	username, _ := claims["username"].(string)
	if username == "" {
		return Error(c, 401, "unauthorized")
	}

	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid cycle id")
	}

	var req transitionRequest
	if err := c.BodyParser(&req); err != nil {
		return Error(c, 400, "invalid request body")
	}
	if req.Status == "" {
		return Error(c, 400, "status is required")
	}

	cycle, err := ctrl.repo.FindByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "cycle not found")
		}
		return Error(c, 500, "failed to fetch cycle")
	}

	// Reopen: closed → active requires mandatory reason
	if req.Status == entities.CycleStatusActive && cycle.Status == entities.CycleStatusClosed {
		if strings.TrimSpace(req.Reason) == "" {
			return Error(c, 400, "Reopen reason is required")
		}
		if err := ctrl.repo.ReopenWithSnapshotSupersede(c.Context(), id, req.Reason, username); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return Error(c, 404, "cycle not found")
			}
			return Error(c, 500, "failed to reopen cycle")
		}
		updated, _ := ctrl.repo.FindByID(c.Context(), id)
		return Success(c, updated)
	}

	if !entities.IsValidTransition(cycle.Status, req.Status) {
		return Error(c, 409, fmt.Sprintf("invalid state transition from %s to %s", cycle.Status, req.Status))
	}

	// Cancellation cascades to objectives and key results
	if req.Status == entities.CycleStatusCancelled {
		if err := ctrl.repo.CancelWithCascade(c.Context(), id, username); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return Error(c, 404, "cycle not found")
			}
			return Error(c, 500, "failed to cancel cycle")
		}
		_ = helper.DeleteData(fmt.Sprintf("dashboard:company:%s", id))
		_ = helper.DeleteByPattern(fmt.Sprintf("dashboard:team:*:%s", id))
		updated, _ := ctrl.repo.FindByID(c.Context(), id)
		return Success(c, updated)
	}

	if err := ctrl.repo.TransitionWithAudit(c.Context(), id, req.Status, username, req.Reason, cycle.Status); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "cycle not found")
		}
		return Error(c, 500, "failed to transition cycle")
	}

	// When closing, create final snapshot
	if req.Status == entities.CycleStatusClosed {
		_ = ctrl.createFinalSnapshot(c, id, username)
	}

	// Invalidate Redis cache for reviewing/closed
	invalidateOn := map[string]bool{
		entities.CycleStatusReviewing: true,
		entities.CycleStatusClosed:    true,
	}
	if invalidateOn[req.Status] {
		_ = helper.DeleteData(fmt.Sprintf("dashboard:company:%s", id))
		_ = helper.DeleteByPattern(fmt.Sprintf("dashboard:team:*:%s", id))
	}

	updated, _ := ctrl.repo.FindByID(c.Context(), id)
	return Success(c, updated)
}

// createFinalSnapshot collects all OKR data and creates a snapshot atomically.
// Returns an error but the caller logs/ignores it since cycle is already closed.
func (ctrl *OKRCycleController) createFinalSnapshot(c *fiber.Ctx, cycleID uuid.UUID, actor string) error {
	ctx := c.Context()

	// Load all objectives (all types)
	objectives, err := ctrl.objectiveRepo.FindByCycle(ctx, cycleID, "", nil)
	if err != nil {
		return err
	}

	// Load KRs per objective
	krsMap := make(map[uuid.UUID][]*entities.KeyResult)
	var allKRIDs []uuid.UUID
	for _, obj := range objectives {
		krs, err := ctrl.krRepo.FindByObjective(ctx, obj.ID)
		if err != nil {
			return err
		}
		krsMap[obj.ID] = krs
		for _, kr := range krs {
			allKRIDs = append(allKRIDs, kr.ID)
		}
	}

	// Batch fetch progress
	progressMap, err := ctrl.krRepo.GetLatestProgressBatch(ctx, allKRIDs)
	if err != nil {
		return err
	}

	// Fetch checkin counts per KR
	checkinCountMap := make(map[uuid.UUID]int64)
	for _, krID := range allKRIDs {
		count, err := ctrl.checkinRepo.CountByCycleAndKR(ctx, cycleID, krID)
		if err != nil {
			return err
		}
		checkinCountMap[krID] = count
	}

	// Fetch weekly progress per objective
	weeklyProgressMap := make(map[uuid.UUID][]port.WeeklyProgress)
	for _, obj := range objectives {
		weekly, err := ctrl.checkinRepo.GetWeeklyProgressByObjective(ctx, obj.ID, cycleID)
		if err != nil {
			return err
		}
		weeklyProgressMap[obj.ID] = weekly
	}

	_, err = ctrl.snapshotRepo.CreateFullSnapshot(ctx, cycleID, actor, objectives, krsMap, progressMap, checkinCountMap, weeklyProgressMap)
	return err
}
