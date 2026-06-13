package piscine

// NRune returns the nth rune of a string (1-indexed).
// Returns 0 if n is out of bounds.
func NRune(s string, n int) rune {
	count := 0
	for _, r := range s {
		count++
		if count == n {
			return r
		}
	}
	return 0
}
