package adapter

import (
	"context"
	"fmt"
	"time"

	"github.com/BralyVN/optima-enduser-backend-adapter/models"
	"github.com/BralyVN/optima-enduser-backend-core/entities"
	"github.com/BralyVN/optima-enduser-backend-core/share/helper"
	coreutils "github.com/BralyVN/optima-enduser-backend-core/share/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// --- Cascade Tree DTOs ---

// CascadeTreeKR is a team-level KR (leaf node).
type CascadeTreeKR struct {
	ID              uuid.UUID `json:"id"`
	Title           string    `json:"title"`
	OwnerUsername   string    `json:"owner_username"`
	CurrentProgress float64   `json:"current_progress"`
}

type CascadeTreeTeamObj struct {
	ID            uuid.UUID        `json:"id"`
	Title         string           `json:"title"`
	TeamID        *uuid.UUID       `json:"team_id,omitempty"`
	TeamName      string           `json:"team_name,omitempty"`
	OwnerUsername string           `json:"owner_username"`
	Progress      float64          `json:"progress"`
	Orphan        bool             `json:"orphan"`
	KeyResults    []*CascadeTreeKR `json:"key_results"`
}

// CascadeTreeCompanyKR is a company-level KR that team objectives commit to.
type CascadeTreeCompanyKR struct {
	ID             uuid.UUID             `json:"id"`
	Title          string                `json:"title"`
	OwnerUsername  string                `json:"owner_username"`
	Progress       float64               `json:"current_progress"`
	TeamObjectives []*CascadeTreeTeamObj `json:"team_objectives"`
}

type CascadeTreeCompanyObj struct {
	ID            uuid.UUID               `json:"id"`
	Title         string                  `json:"title"`
	OwnerUsername string                  `json:"owner_username"`
	Progress      float64                 `json:"progress"`   // avg of own KRs
	KeyResults    []*CascadeTreeCompanyKR `json:"key_results"` // company KRs with nested team objs
}

// --- Dashboard Repository ---

type DashboardRepository struct {
	db *gorm.DB
}

func NewDashboardRepository(db *gorm.DB) *DashboardRepository {
	return &DashboardRepository{db: db}
}

// GetCascadeTree returns the full cascade tree for a cycle (implements IDashboardRepository).
func (r *DashboardRepository) GetCascadeTree(ctx context.Context, cycleID uuid.UUID) (interface{}, error) {
	return r.getCascadeTree(ctx, cycleID)
}

func (r *DashboardRepository) getCascadeTree(ctx context.Context, cycleID uuid.UUID) ([]*CascadeTreeCompanyObj, error) {
	// 1. Company objectives
	var companyObjs []models.Objective
	if err := r.db.WithContext(ctx).
		Where("cycle_id = ? AND objective_type = 'company' AND deleted_at IS NULL", cycleID).
		Find(&companyObjs).Error; err != nil {
		return nil, err
	}

	// 2. Team objectives (with team name)
	type teamObjRow struct {
		models.Objective
		TeamName string
	}
	var teamObjRows []teamObjRow
	r.db.WithContext(ctx).
		Table("objectives").
		Select("objectives.*, COALESCE(teams.name, '') AS team_name").
		Joins("LEFT JOIN teams ON teams.id = objectives.team_id AND teams.deleted_at IS NULL").
		Where("objectives.cycle_id = ? AND objectives.objective_type = 'team' AND objectives.deleted_at IS NULL", cycleID).
		Scan(&teamObjRows)

	// Collect IDs
	companyObjIDs := make([]uuid.UUID, len(companyObjs))
	for i, co := range companyObjs {
		companyObjIDs[i] = co.ID
	}
	teamObjIDs := make([]uuid.UUID, len(teamObjRows))
	for i, to := range teamObjRows {
		teamObjIDs[i] = to.ID
	}

	// 3. Company KRs
	var companyKRs []models.KeyResult
	if len(companyObjIDs) > 0 {
		r.db.WithContext(ctx).Where("objective_id IN ? AND deleted_at IS NULL", companyObjIDs).Find(&companyKRs)
	}

	// 4. Team KRs
	var teamKRs []models.KeyResult
	if len(teamObjIDs) > 0 {
		r.db.WithContext(ctx).Where("objective_id IN ? AND deleted_at IS NULL", teamObjIDs).Find(&teamKRs)
	}

	// 5. Cascade links: team_objective_id → company_kr_id
	var links []models.ObjectiveCascadeLink
	if len(teamObjIDs) > 0 {
		r.db.WithContext(ctx).Where("team_objective_id IN ?", teamObjIDs).Find(&links)
	}

	// 6. Progress for all KRs (company + team)
	allKRIDs := make([]uuid.UUID, 0, len(companyKRs)+len(teamKRs))
	for _, kr := range companyKRs {
		allKRIDs = append(allKRIDs, kr.ID)
	}
	for _, kr := range teamKRs {
		allKRIDs = append(allKRIDs, kr.ID)
	}
	progressByKR := make(map[uuid.UUID]float64)
	if len(allKRIDs) > 0 {
		type krProgress struct {
			KrID            uuid.UUID `gorm:"column:kr_id"`
			CurrentProgress float64   `gorm:"column:current_progress"`
		}
		var rows []krProgress
		r.db.WithContext(ctx).Raw(`
			SELECT kr.id AS kr_id,
			       COALESCE((SELECT progress_after FROM checkins WHERE kr_id = kr.id ORDER BY created_at DESC LIMIT 1), 0) AS current_progress
			FROM key_results kr
			WHERE kr.id = ANY(?)
			  AND kr.deleted_at IS NULL
		`, allKRIDs).Scan(&rows)
		for _, row := range rows {
			progressByKR[row.KrID] = row.CurrentProgress
		}
	}

	// --- Assemble ---

	// Team KRs by objective
	teamKRsByObj := make(map[uuid.UUID][]*CascadeTreeKR)
	for i := range teamKRs {
		kr := &teamKRs[i]
		teamKRsByObj[kr.ObjectiveID] = append(teamKRsByObj[kr.ObjectiveID], &CascadeTreeKR{
			ID:              kr.ID,
			Title:           kr.Title,
			OwnerUsername:   kr.OwnerUsername,
			CurrentProgress: progressByKR[kr.ID],
		})
	}

	// Team objective nodes
	teamObjMap := make(map[uuid.UUID]*CascadeTreeTeamObj)
	for _, row := range teamObjRows {
		krs := teamKRsByObj[row.ID]
		if krs == nil {
			krs = []*CascadeTreeKR{}
		}
		var progress float64
		if len(krs) > 0 {
			sum := 0.0
			for _, kr := range krs {
				sum += kr.CurrentProgress
			}
			progress = sum / float64(len(krs))
		}
		teamObjMap[row.ID] = &CascadeTreeTeamObj{
			ID:            row.ID,
			Title:         row.Title,
			TeamID:        row.TeamID,
			TeamName:      row.TeamName,
			OwnerUsername: row.OwnerUsername,
			Progress:      progress,
			Orphan:        true, // set to false when a cascade link is found
			KeyResults:    krs,
		}
	}

	// Company KR nodes; group team objectives by company_kr_id
	companyKRMap := make(map[uuid.UUID]*CascadeTreeCompanyKR)
	for i := range companyKRs {
		kr := &companyKRs[i]
		companyKRMap[kr.ID] = &CascadeTreeCompanyKR{
			ID:             kr.ID,
			Title:          kr.Title,
			OwnerUsername:  kr.OwnerUsername,
			Progress:       progressByKR[kr.ID],
			TeamObjectives: []*CascadeTreeTeamObj{},
		}
	}

	for _, link := range links {
		if compKR, ok := companyKRMap[link.CompanyKRID]; ok {
			if teamObj, ok := teamObjMap[link.TeamObjectiveID]; ok {
				teamObj.Orphan = false
				compKR.TeamObjectives = append(compKR.TeamObjectives, teamObj)
			}
		}
	}

	// Company KRs by objective
	companyKRsByObj := make(map[uuid.UUID][]*CascadeTreeCompanyKR)
	for i := range companyKRs {
		kr := &companyKRs[i]
		companyKRsByObj[kr.ObjectiveID] = append(companyKRsByObj[kr.ObjectiveID], companyKRMap[kr.ID])
	}

	// Build final result: company objective = avg of its own KRs
	result := make([]*CascadeTreeCompanyObj, len(companyObjs))
	for i, co := range companyObjs {
		krs := companyKRsByObj[co.ID]
		if krs == nil {
			krs = []*CascadeTreeCompanyKR{}
		}
		var progress float64
		if len(krs) > 0 {
			sum := 0.0
			for _, kr := range krs {
				sum += kr.Progress
			}
			progress = sum / float64(len(krs))
		}
		result[i] = &CascadeTreeCompanyObj{
			ID:            co.ID,
			Title:         co.Title,
			OwnerUsername: co.OwnerUsername,
			Progress:      progress,
			KeyResults:    krs,
		}
	}

	return result, nil
}

// GetCompanyDashboard returns company-level OKR metrics for a cycle with Redis caching.
func (r *DashboardRepository) GetCompanyDashboard(ctx context.Context, cycleID uuid.UUID) (*entities.CompanyDashboard, error) {
	cacheKey := fmt.Sprintf("dashboard:company:%s", cycleID)

	// Check Redis cache
	cached, err := helper.GetData[entities.CompanyDashboard](cacheKey)
	if err == nil && cached != nil {
		return cached, nil
	}

	// Count objectives by type
	var companyCount int64
	r.db.WithContext(ctx).Model(&models.Objective{}).
		Where("cycle_id = ? AND objective_type = 'company' AND deleted_at IS NULL", cycleID).
		Count(&companyCount)

	var teamCount int64
	r.db.WithContext(ctx).Model(&models.Objective{}).
		Where("cycle_id = ? AND objective_type = 'team' AND deleted_at IS NULL", cycleID).
		Count(&teamCount)

	// Get all objectives to compute progress and status
	var objs []models.Objective
	r.db.WithContext(ctx).
		Where("cycle_id = ? AND deleted_at IS NULL", cycleID).
		Find(&objs)

	objIDs := make([]uuid.UUID, len(objs))
	for i, o := range objs {
		objIDs[i] = o.ID
	}

	// Get KRs for all objectives
	var krs []models.KeyResult
	if len(objIDs) > 0 {
		r.db.WithContext(ctx).Where("objective_id IN ? AND deleted_at IS NULL", objIDs).Find(&krs)
	}

	// Latest progress per KR
	krIDs := make([]uuid.UUID, len(krs))
	for i, kr := range krs {
		krIDs[i] = kr.ID
	}

	progressByKR := make(map[uuid.UUID]float64)
	if len(krIDs) > 0 {
		type row struct {
			KrID     uuid.UUID `gorm:"column:kr_id"`
			Progress float64   `gorm:"column:progress"`
		}
		var rows []row
		r.db.WithContext(ctx).Raw(`
			SELECT DISTINCT ON (kr_id) kr_id,
			       progress_after AS progress
			FROM checkins
			WHERE kr_id IN ?
			ORDER BY kr_id, created_at DESC
		`, krIDs).Scan(&rows)
		for _, row := range rows {
			progressByKR[row.KrID] = row.Progress
		}
	}

	// Progress per objective
	progByObj := make(map[uuid.UUID]float64)
	for _, kr := range krs {
		progByObj[kr.ObjectiveID] += progressByKR[kr.ID]
	}
	krCountByObj := make(map[uuid.UUID]int)
	for _, kr := range krs {
		krCountByObj[kr.ObjectiveID]++
	}

	var totalProgress float64
	statusCounts := map[string]int{"on_track": 0, "at_risk": 0, "off_track": 0, "completed": 0}
	for _, obj := range objs {
		cnt := krCountByObj[obj.ID]
		var avgProg float64
		if cnt > 0 {
			avgProg = progByObj[obj.ID] / float64(cnt)
		}
		totalProgress += avgProg
		st := coreutils.GetOKRStatus(avgProg)
		statusCounts[st]++
	}
	var avgProgress float64
	if len(objs) > 0 {
		avgProgress = totalProgress / float64(len(objs))
	}

	// Check-in rate this week
	now := time.Now()
	weekStart := coreutils.StartOfWeek(now)
	weekEnd := coreutils.EndOfWeek(now)

	var checkedInCount int64
	if len(krIDs) > 0 {
		r.db.WithContext(ctx).Model(&models.Checkin{}).
			Where("kr_id IN ? AND created_at >= ? AND created_at <= ?", krIDs, weekStart, weekEnd).
			Distinct("kr_id").
			Count(&checkedInCount)
	}
	var checkinRate float64
	if len(krIDs) > 0 {
		checkinRate = float64(checkedInCount) / float64(len(krIDs)) * 100
	}

	// Teams without check-in this week
	type teamRow struct {
		TeamID   uuid.UUID `gorm:"column:team_id"`
		TeamName string    `gorm:"column:team_name"`
	}
	var teamsWithoutCheckin []teamRow
	r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT t.id AS team_id, t.name AS team_name
		FROM teams t
		JOIN objectives o ON o.team_id = t.id AND o.cycle_id = ? AND o.deleted_at IS NULL
		JOIN key_results kr ON kr.objective_id = o.id AND kr.deleted_at IS NULL
		LEFT JOIN checkins c ON c.kr_id = kr.id AND c.created_at >= ? AND c.created_at <= ?
		WHERE c.id IS NULL AND t.deleted_at IS NULL
	`, cycleID, weekStart, weekEnd).Scan(&teamsWithoutCheckin)

	teamsNoCheckin := make([]entities.TeamCheckinStatus, len(teamsWithoutCheckin))
	for i, t := range teamsWithoutCheckin {
		teamsNoCheckin[i] = entities.TeamCheckinStatus{TeamID: t.TeamID, TeamName: t.TeamName}
	}

	// Orphan team objectives
	var orphanCount int64
	r.db.WithContext(ctx).Raw(`
		SELECT COUNT(*)
		FROM objectives o
		WHERE o.cycle_id = ?
		  AND o.objective_type = 'team'
		  AND o.deleted_at IS NULL
		  AND NOT EXISTS (
		      SELECT 1 FROM objective_cascade_links l WHERE l.team_objective_id = o.id
		  )
	`, cycleID).Scan(&orphanCount)

	dashboard := &entities.CompanyDashboard{
		CycleID:                cycleID.String(),
		TotalCompanyObjectives: int(companyCount),
		TotalTeamObjectives:    int(teamCount),
		AvgProgress:            avgProgress,
		ObjectivesByStatus:     statusCounts,
		CheckinRateThisWeek:    checkinRate,
		TeamsWithoutCheckin:    teamsNoCheckin,
		OrphanTeamObjectives:   int(orphanCount),
	}

	// Cache with 30s TTL
	_ = helper.SetData(cacheKey, dashboard, 30*time.Second)

	return dashboard, nil
}

// GetTeamDashboard returns team-level OKR metrics for a cycle.
func (r *DashboardRepository) GetTeamDashboard(ctx context.Context, teamID, cycleID uuid.UUID) (*entities.TeamDashboard, error) {
	cacheKey := fmt.Sprintf("dashboard:team:%s:%s", teamID, cycleID)

	// Check Redis cache
	cached, err := helper.GetData[entities.TeamDashboard](cacheKey)
	if err == nil && cached != nil {
		return cached, nil
	}

	// Get team objectives
	var objs []models.Objective
	r.db.WithContext(ctx).
		Where("cycle_id = ? AND team_id = ? AND deleted_at IS NULL", cycleID, teamID).
		Find(&objs)

	objIDs := make([]uuid.UUID, len(objs))
	for i, o := range objs {
		objIDs[i] = o.ID
	}

	// KRs for these objectives
	var krs []models.KeyResult
	if len(objIDs) > 0 {
		r.db.WithContext(ctx).Where("objective_id IN ? AND deleted_at IS NULL", objIDs).Find(&krs)
	}

	krIDs := make([]uuid.UUID, len(krs))
	for i, kr := range krs {
		krIDs[i] = kr.ID
	}

	// Progress per KR
	progressByKR := make(map[uuid.UUID]float64)
	if len(krIDs) > 0 {
		type row struct {
			KrID     uuid.UUID `gorm:"column:kr_id"`
			Progress float64   `gorm:"column:progress"`
		}
		var rows []row
		r.db.WithContext(ctx).Raw(`
			SELECT DISTINCT ON (kr_id) kr_id, progress_after AS progress
			FROM checkins
			WHERE kr_id = ANY(?)
			ORDER BY kr_id, created_at DESC
		`, krIDs).Scan(&rows)
		for _, row := range rows {
			progressByKR[row.KrID] = row.Progress
		}
	}

	progByObj := make(map[uuid.UUID]float64)
	krCountByObj := make(map[uuid.UUID]int)
	for _, kr := range krs {
		progByObj[kr.ObjectiveID] += progressByKR[kr.ID]
		krCountByObj[kr.ObjectiveID]++
	}

	var totalProgress float64
	statusCounts := map[string]int{"on_track": 0, "at_risk": 0, "off_track": 0, "completed": 0}
	for _, obj := range objs {
		cnt := krCountByObj[obj.ID]
		var avgProg float64
		if cnt > 0 {
			avgProg = progByObj[obj.ID] / float64(cnt)
		}
		totalProgress += avgProg
		st := coreutils.GetOKRStatus(avgProg)
		statusCounts[st]++
	}
	var avgProgress float64
	if len(objs) > 0 {
		avgProgress = totalProgress / float64(len(objs))
	}

	// Check-in rate this week
	now := time.Now()
	weekStart := coreutils.StartOfWeek(now)
	weekEnd := coreutils.EndOfWeek(now)

	var checkedInCount int64
	if len(krIDs) > 0 {
		r.db.WithContext(ctx).Model(&models.Checkin{}).
			Where("kr_id IN ? AND created_at >= ? AND created_at <= ?", krIDs, weekStart, weekEnd).
			Distinct("kr_id").
			Count(&checkedInCount)
	}
	var checkinRate float64
	if len(krIDs) > 0 {
		checkinRate = float64(checkedInCount) / float64(len(krIDs)) * 100
	}

	// KRs without check-in this week
	var krsWithoutCheckin int64
	if len(krIDs) > 0 {
		r.db.WithContext(ctx).Raw(`
			SELECT COUNT(DISTINCT kr.id)
			FROM key_results kr
			LEFT JOIN checkins c ON c.kr_id = kr.id AND c.created_at >= ? AND c.created_at <= ?
			WHERE kr.id = ANY(?) AND c.id IS NULL AND kr.deleted_at IS NULL
		`, weekStart, weekEnd, krIDs).Scan(&krsWithoutCheckin)
	}

	dashboard := &entities.TeamDashboard{
		TeamID:              teamID,
		CycleID:             cycleID.String(),
		TotalObjectives:     len(objs),
		AvgProgress:         avgProgress,
		ObjectivesByStatus:  statusCounts,
		CheckinRateThisWeek: checkinRate,
		KRsWithoutCheckin:   int(krsWithoutCheckin),
	}

	// Cache with 30s TTL
	_ = helper.SetData(cacheKey, dashboard, 30*time.Second)

	return dashboard, nil
}

// GetCheckinRate returns check-in rate per team and overall for a given week.
func (r *DashboardRepository) GetCheckinRate(ctx context.Context, cycleID uuid.UUID, weekNumber int) (*entities.CheckinRateReport, error) {
	type teamRateRow struct {
		TeamID    uuid.UUID `gorm:"column:team_id"`
		TeamName  string    `gorm:"column:team_name"`
		CheckedIn int       `gorm:"column:checked_in"`
		Total     int       `gorm:"column:total"`
	}
	var rows []teamRateRow
	r.db.WithContext(ctx).Raw(`
		SELECT
		    t.id AS team_id,
		    t.name AS team_name,
		    COUNT(DISTINCT CASE WHEN c.week_number = ? THEN kr.id END) AS checked_in,
		    COUNT(DISTINCT kr.id) AS total
		FROM teams t
		JOIN objectives o ON o.team_id = t.id AND o.cycle_id = ? AND o.deleted_at IS NULL
		JOIN key_results kr ON kr.objective_id = o.id AND kr.deleted_at IS NULL
		LEFT JOIN checkins c ON c.kr_id = kr.id AND c.cycle_id = ?
		WHERE t.deleted_at IS NULL
		GROUP BY t.id, t.name
	`, weekNumber, cycleID, cycleID).Scan(&rows)

	teamRates := make([]entities.TeamCheckinRate, len(rows))
	var totalChecked, totalKRs int
	for i, row := range rows {
		var rate float64
		if row.Total > 0 {
			rate = float64(row.CheckedIn) / float64(row.Total) * 100
		}
		teamRates[i] = entities.TeamCheckinRate{
			TeamID:    row.TeamID,
			TeamName:  row.TeamName,
			Rate:      rate,
			CheckedIn: row.CheckedIn,
			Total:     row.Total,
		}
		totalChecked += row.CheckedIn
		totalKRs += row.Total
	}

	var companyRate float64
	if totalKRs > 0 {
		companyRate = float64(totalChecked) / float64(totalKRs) * 100
	}

	return &entities.CheckinRateReport{
		CycleID:     cycleID.String(),
		WeekNumber:  weekNumber,
		CompanyRate: companyRate,
		TeamRates:   teamRates,
	}, nil
}
