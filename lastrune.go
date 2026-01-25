package piscine

func LastRune(s string) rune {
	count := ' '
	for _, r := range s {
		count = r
	}
	return count
}
