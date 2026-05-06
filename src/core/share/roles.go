package share

const (
	SystemRoleAdmin      = "admin"
	SystemRoleLeadership = "leadership"
	SystemRoleMember     = "member"
)

// GetSystemRole derives the system-level role from JWT claims.
// role_global may be string, []string, or []interface{}.
func GetSystemRole(claims map[string]interface{}) string {
	roleGlobal, ok := claims["role_global"]
	if !ok {
		return SystemRoleMember
	}
	contains := func(target string) bool {
		switch v := roleGlobal.(type) {
		case string:
			return v == target
		case []interface{}:
			for _, item := range v {
				if s, ok := item.(string); ok && s == target {
					return true
				}
			}
		case []string:
			for _, s := range v {
				if s == target {
					return true
				}
			}
		}
		return false
	}
	if contains("admin-sso") {
		return SystemRoleAdmin
	}
	if contains("member-sso") {
		return SystemRoleLeadership
	}
	return SystemRoleMember
}

func IsAdmin(claims map[string]interface{}) bool {
	return GetSystemRole(claims) == SystemRoleAdmin
}

func IsLeadership(claims map[string]interface{}) bool {
	return GetSystemRole(claims) == SystemRoleLeadership
}
