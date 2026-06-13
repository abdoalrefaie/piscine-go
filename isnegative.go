package piscine

import "github.com/01-edu/z01"

// IsNegative prints 'T' followed by a newline if the number is negative,
// otherwise prints 'F'.
func IsNegative(nb int) {
	if nb < 0 {
		z01.PrintRune('T')
		z01.PrintRune('\n')
	} else {
		z01.PrintRune('F')
		z01.PrintRune('\n')
	}
}
