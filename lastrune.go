package piscine

// LastRune returns the last rune of a string. Returns a space if the string is empty.
func LastRune(s string) rune {
	var last rune
	for _, r := range s {
		last = r
	}
	return last
}
