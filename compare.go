package piscine

// Compare compares two strings lexicographically.
// Returns 1 if a > b, -1 if a < b, and 0 if they are equal.
func Compare(a, b string) int {
	if a > b {
		return 1
	} else if a < b {
		return -1
	} else {
		return 0
	}
}
