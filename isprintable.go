package piscine

// IsPrintable returns true if the string contains only printable ASCII characters
// (rune values 32-127 inclusive).
func IsPrintable(s string) bool {
	for _, r := range s {
		if r < 32 || r > 126 {
			return false
		}
	}
	return len(s) > 0
}
