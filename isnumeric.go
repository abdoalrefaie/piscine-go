package piscine

// IsNumeric returns true if the string contains only numeric characters (0-9).
func IsNumeric(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return len(s) > 0
}
