package utils

// GetOKRStatus returns a descriptive status string based on progress percentage.
func GetOKRStatus(progress float64) string {
	if progress >= 100 {
		return "completed"
	}
	if progress >= 70 {
		return "on_track"
	}
	if progress >= 40 {
		return "at_risk"
	}
	return "off_track"
}

// FinalStatusFromScore returns the final achievement label for a snapshot entry.
func FinalStatusFromScore(score float64, cancelled bool) string {
	if cancelled {
		return "Cancelled"
	}
	if score >= 90 {
		return "Achieved"
	}
	if score >= 70 {
		return "Partially Achieved"
	}
	if score >= 40 {
		return "Not Achieved"
	}
	if score > 0 {
		return "Critical"
	}
	return "Not Started"
}
