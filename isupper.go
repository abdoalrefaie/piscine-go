package piscine

// IsUpper returns true if the string contains only uppercase letters (A-Z).
func IsUpper(s string) bool {
	for _, r := range s {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return len(s) > 0
}
