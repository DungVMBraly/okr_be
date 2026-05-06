package controllers

import (
	"github.com/BralyVN/optima-enduser-backend-core/port"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type DashboardController struct {
	dashboardRepo port.IDashboardRepository
	checkinRepo   port.ICheckinRepository
}

func NewDashboardController(dashboardRepo port.IDashboardRepository, checkinRepo port.ICheckinRepository) *DashboardController {
	return &DashboardController{dashboardRepo: dashboardRepo, checkinRepo: checkinRepo}
}

// GetCascadeTree GET /api/v1/cascade-tree?cycle_id=:id
func (ctrl *DashboardController) GetCascadeTree(c *fiber.Ctx) error {
	cycleIDStr := c.Query("cycle_id")
	cycleID, err := uuid.Parse(cycleIDStr)
	if err != nil {
		return Error(c, 400, "invalid cycle_id")
	}

	tree, err := ctrl.dashboardRepo.GetCascadeTree(c.Context(), cycleID)
	if err != nil {
		return Error(c, 500, err.Error())
	}
	return Success(c, tree)
}

// GetCompanyDashboard GET /api/v1/dashboard/company?cycle_id=
func (ctrl *DashboardController) GetCompanyDashboard(c *fiber.Ctx) error {
	cycleIDStr := c.Query("cycle_id")
	cycleID, err := uuid.Parse(cycleIDStr)
	if err != nil {
		return Error(c, 400, "invalid cycle_id")
	}

	dashboard, err := ctrl.dashboardRepo.GetCompanyDashboard(c.Context(), cycleID)
	if err != nil {
		return Error(c, 500, "failed to fetch company dashboard")
	}
	return Success(c, dashboard)
}

// GetTeamDashboard GET /api/v1/dashboard/team/:teamId?cycle_id=
func (ctrl *DashboardController) GetTeamDashboard(c *fiber.Ctx) error {
	teamIDStr := c.Params("teamId")
	teamID, err := uuid.Parse(teamIDStr)
	if err != nil {
		return Error(c, 400, "invalid team_id")
	}

	cycleIDStr := c.Query("cycle_id")
	cycleID, err := uuid.Parse(cycleIDStr)
	if err != nil {
		return Error(c, 400, "invalid cycle_id")
	}

	dashboard, err := ctrl.dashboardRepo.GetTeamDashboard(c.Context(), teamID, cycleID)
	if err != nil {
		return Error(c, 500, "failed to fetch team dashboard")
	}
	return Success(c, dashboard)
}

// GetCheckinRate GET /api/v1/dashboard/checkin-rate?cycle_id=&week_number=
func (ctrl *DashboardController) GetCheckinRate(c *fiber.Ctx) error {
	cycleIDStr := c.Query("cycle_id")
	cycleID, err := uuid.Parse(cycleIDStr)
	if err != nil {
		return Error(c, 400, "invalid cycle_id")
	}

	weekNumber := c.QueryInt("week_number", 0)
	if weekNumber <= 0 {
		return Error(c, 400, "week_number must be a positive integer")
	}

	report, err := ctrl.dashboardRepo.GetCheckinRate(c.Context(), cycleID, weekNumber)
	if err != nil {
		return Error(c, 500, "failed to fetch checkin rate")
	}
	return Success(c, report)
}

// GetTrend GET /api/v1/objectives/:id/trend?cycle_id=
func (ctrl *DashboardController) GetTrend(c *fiber.Ctx) error {
	objectiveIDStr := c.Params("id")
	objectiveID, err := uuid.Parse(objectiveIDStr)
	if err != nil {
		return Error(c, 400, "invalid objective id")
	}

	cycleIDStr := c.Query("cycle_id")
	cycleID, err := uuid.Parse(cycleIDStr)
	if err != nil {
		return Error(c, 400, "invalid cycle_id")
	}

	weekly, err := ctrl.checkinRepo.GetWeeklyProgressByObjective(c.Context(), objectiveID, cycleID)
	if err != nil {
		return Error(c, 500, "failed to fetch trend data")
	}

	// Convert to TrendPoint slice
	type TrendPoint struct {
		WeekNumber int `json:"week_number"`
		Progress   int `json:"progress"`
	}
	points := make([]TrendPoint, len(weekly))
	for i, wp := range weekly {
		points[i] = TrendPoint{WeekNumber: wp.WeekNumber, Progress: wp.Progress}
	}
	if points == nil {
		points = []TrendPoint{}
	}
	return Success(c, points)
}
