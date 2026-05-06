package entities

// TeamMemberWithTeam is a join result used by FindAllByUsername.
type TeamMemberWithTeam struct {
	TeamID   string `json:"team_id"`
	TeamName string `json:"team_name"`
	Role     string `json:"role"`
}

// ProfileResponse is the payload for GET /api/v1/me.
type ProfileResponse struct {
	Username   string               `json:"username"`
	SystemRole string               `json:"system_role"`
	Teams      []TeamMemberWithTeam `json:"teams"`
}
