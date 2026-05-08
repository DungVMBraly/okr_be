package controllers

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/BralyVN/optima-enduser-backend-core/port"
	"github.com/BralyVN/optima-enduser-backend-core/share/utils"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CheckinController struct {
	checkinRepo   port.ICheckinRepository
	krRepo        port.IKeyResultRepository
	objectiveRepo port.IObjectiveRepository
	cycleRepo     port.IOKRCycleRepository
	auditRepo     port.IAuditLogRepository
}

func NewCheckinController(
	checkinRepo port.ICheckinRepository,
	krRepo port.IKeyResultRepository,
	objectiveRepo port.IObjectiveRepository,
	cycleRepo port.IOKRCycleRepository,
	auditRepo port.IAuditLogRepository,
) *CheckinController {
	return &CheckinController{
		checkinRepo:   checkinRepo,
		krRepo:        krRepo,
		objectiveRepo: objectiveRepo,
		cycleRepo:     cycleRepo,
		auditRepo:     auditRepo,
	}
}

type submitCheckinRequest struct {
	Progress    int      `json:"progress"`
	ActualValue *float64 `json:"actual_value"`
	ActualUnit  string   `json:"actual_unit"`
	Note        string   `json:"note"`
}

// SubmitCheckin godoc
// @Summary      Submit a weekly check-in for a Key Result
// @Tags         checkins
// @Accept       json
// @Produce      json
// @Param        id    path  string                true  "Key Result ID"
// @Param        body  body  submitCheckinRequest  true  "Check-in data"
// @Success      201   {object}  entities.Checkin
// @Router       /api/v1/key-results/{id}/checkins [post]
func (ctrl *CheckinController) SubmitCheckin(c *fiber.Ctx) error {
	claims, _ := c.Locals("claims").(map[string]interface{})
	username, _ := claims["username"].(string)
	if username == "" {
		return Error(c, 401, "unauthorized")
	}

	krID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid key result id")
	}

	var req submitCheckinRequest
	if err := c.BodyParser(&req); err != nil {
		return Error(c, 400, "invalid request body")
	}

	kr, err := ctrl.krRepo.FindByID(c.Context(), krID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "key result not found")
		}
		return Error(c, 500, "failed to load key result")
	}

	progressAfter := req.Progress
	if req.ActualValue != nil && kr.TargetValue != nil && *kr.TargetValue > 0 {
		calculated := int(math.Round(*req.ActualValue / *kr.TargetValue * 100))
		if calculated > 100 {
			calculated = 100
		} else if calculated < 0 {
			calculated = 0
		}
		progressAfter = calculated
	} else if req.Progress < 0 || req.Progress > 100 {
		return Error(c, 400, "progress must be between 0 and 100")
	}

	obj, err := ctrl.objectiveRepo.FindByID(c.Context(), kr.ObjectiveID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "objective not found")
		}
		return Error(c, 500, "failed to load objective")
	}

	cycle, err := ctrl.cycleRepo.FindByID(c.Context(), obj.CycleID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return Error(c, 404, "cycle not found")
		}
		return Error(c, 500, "failed to load cycle")
	}
	if cycle.Status != "active" {
		return Error(c, 409, "Cycle is not active")
	}

	progressBefore, err := ctrl.checkinRepo.GetLatestProgressByKR(c.Context(), krID)
	if err != nil {
		return Error(c, 500, "failed to get current progress")
	}

	now := time.Now()
	weekNumber := utils.CalculateWeekNumber(cycle.StartDate, now)

	checkin := &entities.Checkin{
		KrID:           krID,
		CycleID:        cycle.ID,
		Submitter:      username,
		WeekNumber:     weekNumber,
		ProgressBefore: progressBefore,
		ProgressAfter:  progressAfter,
		ActualValue:    req.ActualValue,
		ActualUnit:     req.ActualUnit,
		Note:           req.Note,
		CreatedBy:      username,
	}
	if err := ctrl.checkinRepo.Create(c.Context(), checkin); err != nil {
		return Error(c, 500, "failed to create checkin")
	}
	_ = ctrl.auditRepo.Create(c.Context(), &entities.AuditLog{
		EntityType: "key_result",
		EntityID:   krID,
		Actor:      username,
		Action:     "checkin",
		NewValue:   fmt.Sprintf(`{"progress_before":%d,"progress_after":%d}`, progressBefore, progressAfter),
		CreatedBy:  username,
	})
	return Success201(c, checkin)
}

// ListCheckins godoc
// @Summary      List check-ins for a Key Result
// @Tags         checkins
// @Produce      json
// @Param        id  path  string  true  "Key Result ID"
// @Success      200  {array}  entities.Checkin
// @Router       /api/v1/key-results/{id}/checkins [get]
func (ctrl *CheckinController) ListCheckins(c *fiber.Ctx) error {
	krID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return Error(c, 400, "invalid key result id")
	}

	checkins, err := ctrl.checkinRepo.FindByKR(c.Context(), krID)
	if err != nil {
		return Error(c, 500, "failed to list checkins")
	}
	if checkins == nil {
		checkins = []*entities.Checkin{}
	}
	return Success(c, checkins)
}
