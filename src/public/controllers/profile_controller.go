package controllers

import (
	"strings"
	"time"

	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/BralyVN/optima-enduser-backend-core/port"
	"github.com/BralyVN/optima-enduser-backend-core/share/utils"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type ProfileController struct {
	memberRepo    port.ITeamMemberRepository
	krRepo        port.IKeyResultRepository
	checkinRepo   port.ICheckinRepository
	objectiveRepo port.IObjectiveRepository
	teamRepo      port.ITeamRepository
	cycleRepo     port.IOKRCycleRepository
}

func NewProfileController(
	memberRepo port.ITeamMemberRepository,
	krRepo port.IKeyResultRepository,
	checkinRepo port.ICheckinRepository,
	objectiveRepo port.IObjectiveRepository,
	teamRepo port.ITeamRepository,
	cycleRepo port.IOKRCycleRepository,
) *ProfileController {
	return &ProfileController{
		memberRepo:    memberRepo,
		krRepo:        krRepo,
		checkinRepo:   checkinRepo,
		objectiveRepo: objectiveRepo,
		teamRepo:      teamRepo,
		cycleRepo:     cycleRepo,
	}
}

// GetMe godoc
// @Summary      Get current user profile
// @Tags         profile
// @Produce      json
// @Success      200  {object}  entities.ProfileResponse
// @Router       /api/v1/me [get]
func (ctrl *ProfileController) GetMe(c *fiber.Ctx) error {
	claims, _ := c.Locals("claims").(map[string]interface{})
	username, _ := claims["username"].(string)
	if username == "" {
		return Error(c, 401, "unable to identify authenticated user")
	}

	teams, err := ctrl.memberRepo.FindAllByUsername(c.Context(), username)
	if err != nil {
		return Error(c, 500, "failed to load team memberships")
	}

	teamList := make([]entities.TeamMemberWithTeam, 0, len(teams))
	for _, t := range teams {
		teamList = append(teamList, *t)
	}

	return Success(c, entities.ProfileResponse{
		Username:   username,
		SystemRole: systemRoleFromClaims(claims),
		Teams:      teamList,
	})
}

type myKRResponse struct {
	ID                  uuid.UUID                    `json:"id"`
	Title               string                       `json:"title"`
	ObjectiveID         uuid.UUID                    `json:"objective_id"`
	ObjectiveTitle      string                       `json:"objective_title"`
	CompanyLinks        []entities.CompanyLinkSummary `json:"company_links,omitempty"`
	TargetValue         *float64                     `json:"target_value,omitempty"`
	Unit                string                       `json:"unit,omitempty"`
	CurrentProgress     int                          `json:"current_progress"`
	LatestActualValue   *float64                     `json:"latest_actual_value,omitempty"`
	LastCheckinAt       *time.Time                   `json:"last_checkin_at"`
	Status              string                       `json:"status"`
	CheckedInThisWeek   bool                         `json:"checked_in_this_week"`
}

// GetMyKeyResults godoc
// @Summary      Get Key Results assigned to the current user in a cycle
// @Tags         profile
// @Produce      json
// @Param        cycle_id  query  string  true  "Cycle ID"
// @Success      200  {array}  myKRResponse
// @Router       /api/v1/me/key-results [get]
func (ctrl *ProfileController) GetMyKeyResults(c *fiber.Ctx) error {
	claims, _ := c.Locals("claims").(map[string]interface{})
	username, _ := claims["username"].(string)
	if username == "" {
		return Error(c, 401, "unauthorized")
	}

	cycleIDStr := c.Query("cycle_id")
	if cycleIDStr == "" {
		return Error(c, 400, "cycle_id is required")
	}
	cycleID, err := uuid.Parse(cycleIDStr)
	if err != nil {
		return Error(c, 400, "invalid cycle_id")
	}

	krs, err := ctrl.krRepo.FindAssignedToUser(c.Context(), username, cycleID)
	if err != nil {
		return Error(c, 500, "failed to load key results")
	}

	if len(krs) == 0 {
		return Success(c, []myKRResponse{})
	}

	krIDs := make([]uuid.UUID, len(krs))
	for i, kr := range krs {
		krIDs[i] = kr.ID
	}

	latestMap, err := ctrl.krRepo.GetLatestCheckinBatch(c.Context(), krIDs)
	if err != nil {
		return Error(c, 500, "failed to load progress")
	}

	lastCheckinMap, err := ctrl.checkinRepo.GetLastCheckinAtBatch(c.Context(), krIDs)
	if err != nil {
		return Error(c, 500, "failed to load checkin times")
	}

	// batch-load objective titles + cascade links
	objIDSet := make(map[uuid.UUID]struct{})
	for _, kr := range krs {
		objIDSet[kr.ObjectiveID] = struct{}{}
	}
	objIDs := make([]uuid.UUID, 0, len(objIDSet))
	objTitleMap := make(map[uuid.UUID]string, len(objIDSet))
	for objID := range objIDSet {
		obj, err := ctrl.objectiveRepo.FindByID(c.Context(), objID)
		if err == nil {
			objTitleMap[objID] = obj.Title
			objIDs = append(objIDs, objID)
		}
	}
	cascadeMap, _ := ctrl.objectiveRepo.GetCascadeLinks(c.Context(), objIDs)

	cycle, err := ctrl.cycleRepo.FindByID(c.Context(), cycleID)
	if err != nil {
		return Error(c, 500, "failed to load cycle")
	}
	currentWeek := utils.CalculateWeekNumber(cycle.StartDate, time.Now())
	checkedInMap, err := ctrl.checkinRepo.HasCheckedInThisWeekBatch(c.Context(), krIDs, cycleID, currentWeek)
	if err != nil {
		return Error(c, 500, "failed to load checkin status")
	}

	result := make([]myKRResponse, len(krs))
	for i, kr := range krs {
		ci := latestMap[kr.ID]
		links := cascadeMap[kr.ObjectiveID]
		if links == nil {
			links = []entities.CompanyLinkSummary{}
		}
		result[i] = myKRResponse{
			ID:                  kr.ID,
			Title:               kr.Title,
			ObjectiveID:         kr.ObjectiveID,
			ObjectiveTitle:      objTitleMap[kr.ObjectiveID],
			CompanyLinks:        links,
			TargetValue:         kr.TargetValue,
			Unit:                kr.Unit,
			CurrentProgress:     ci.Progress,
			LatestActualValue:   ci.ActualValue,
			LastCheckinAt:       lastCheckinMap[kr.ID],
			Status:              kr.Status,
			CheckedInThisWeek:   checkedInMap[kr.ID],
		}
	}
	return Success(c, result)
}

// GetMyCheckinsThisWeek godoc
// @Summary      Get KR IDs the current user has checked in this week
// @Tags         profile
// @Produce      json
// @Param        cycle_id  query  string  true  "Cycle ID"
// @Success      200  {array}  string
// @Router       /api/v1/me/checkins/this-week [get]
func (ctrl *ProfileController) GetMyCheckinsThisWeek(c *fiber.Ctx) error {
	claims, _ := c.Locals("claims").(map[string]interface{})
	username, _ := claims["username"].(string)
	if username == "" {
		return Error(c, 401, "unauthorized")
	}
	cycleIDStr := c.Query("cycle_id")
	if cycleIDStr == "" {
		return Error(c, 400, "cycle_id is required")
	}
	cycleID, err := uuid.Parse(cycleIDStr)
	if err != nil {
		return Error(c, 400, "invalid cycle_id")
	}
	cycle, err := ctrl.cycleRepo.FindByID(c.Context(), cycleID)
	if err != nil {
		return Error(c, 500, "failed to load cycle")
	}
	currentWeek := utils.CalculateWeekNumber(cycle.StartDate, time.Now())
	ids, err := ctrl.checkinRepo.GetCheckedInKRIDsThisWeek(c.Context(), cycleID, username, currentWeek)
	if err != nil {
		return Error(c, 500, "failed to load checkin status")
	}
	strs := make([]string, len(ids))
	for i, id := range ids {
		strs[i] = id.String()
	}
	return Success(c, strs)
}

// GetMyTeams godoc
// @Summary      Get teams the current user belongs to
// @Tags         profile
// @Produce      json
// @Success      200  {array}  entities.TeamMember
// @Router       /api/v1/me/teams [get]
func (ctrl *ProfileController) GetMyTeams(c *fiber.Ctx) error {
	claims, _ := c.Locals("claims").(map[string]interface{})
	username, _ := claims["username"].(string)
	if username == "" {
		username, _ = claims["preferred_username"].(string)
	}
	if username == "" {
		return Error(c, 401, "unable to identify authenticated user")
	}

	memberships, err := ctrl.teamRepo.FindMembershipsByUsername(c.Context(), username)
	if err != nil {
		return Error(c, 500, "failed to fetch team memberships")
	}
	return Success(c, memberships)
}

func systemRoleFromClaims(claims map[string]interface{}) string {
	if rg, ok := claims["role_global"].(string); ok && rg != "" {
		for _, privileged := range []string{"admin", "leadership", "team_lead"} {
			if strings.Contains(rg, privileged) {
				return privileged
			}
		}
		return rg
	}
	if r, ok := claims["roles"].(string); ok && r != "" {
		return r
	}
	return "member"
}
