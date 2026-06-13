package piscine

// FirstRune returns the first rune of a string.
// Returns a space if the string is empty.
func FirstRune(s string) rune {
	for _, r := range s {
		return r
	}
	return ' '
}
