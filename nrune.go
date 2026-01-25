package piscine

// import "github.com/01-edu/z01"

func NRune(s string, n int) rune {
	count := 0
	out := ' '
	for _, r := range s {
		// z01.PrintRune(r)
		// z01.PrintRune('\n')
		count++
		if count == n {
			return r
		}
	}
	if out == ' ' {
		return 0
	}
	return out
}
