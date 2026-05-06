package entities

import "github.com/google/uuid"

// CompanyDashboard holds company-level OKR metrics for a cycle.
type CompanyDashboard struct {
	CycleID              string                  `json:"cycle_id"`
	TotalCompanyObjectives int                   `json:"total_company_objectives"`
	TotalTeamObjectives    int                   `json:"total_team_objectives"`
	AvgProgress            float64               `json:"avg_progress"`
	ObjectivesByStatus     map[string]int        `json:"objectives_by_status"`
	CheckinRateThisWeek    float64               `json:"checkin_rate_this_week"`
	TeamsWithoutCheckin    []TeamCheckinStatus   `json:"teams_without_checkin"`
	OrphanTeamObjectives   int                   `json:"orphan_team_objectives"`
}

// TeamCheckinStatus holds a team's check-in status.
type TeamCheckinStatus struct {
	TeamID   uuid.UUID `json:"team_id"`
	TeamName string    `json:"team_name"`
}

// TeamDashboard holds team-level OKR metrics for a cycle.
type TeamDashboard struct {
	TeamID                uuid.UUID         `json:"team_id"`
	CycleID               string            `json:"cycle_id"`
	TotalObjectives       int               `json:"total_objectives"`
	AvgProgress           float64           `json:"avg_progress"`
	ObjectivesByStatus    map[string]int    `json:"objectives_by_status"`
	CheckinRateThisWeek   float64           `json:"checkin_rate_this_week"`
	KRsWithoutCheckin     int               `json:"krs_without_checkin_this_week"`
}

// CheckinRateReport holds check-in rate data per team and overall.
type CheckinRateReport struct {
	CycleID        string               `json:"cycle_id"`
	WeekNumber     int                  `json:"week_number"`
	CompanyRate    float64              `json:"company_rate"`
	TeamRates      []TeamCheckinRate    `json:"team_rates"`
}

// TeamCheckinRate holds check-in rate for a single team.
type TeamCheckinRate struct {
	TeamID     uuid.UUID `json:"team_id"`
	TeamName   string    `json:"team_name"`
	Rate       float64   `json:"rate"`
	CheckedIn  int       `json:"checked_in"`
	Total      int       `json:"total"`
}

// TrendPoint represents progress at a specific week.
type TrendPoint struct {
	WeekNumber int `json:"week_number"`
	Progress   int `json:"progress"`
}
