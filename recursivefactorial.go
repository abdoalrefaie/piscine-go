package piscine

// RecursiveFactorial computes the factorial of a non-negative integer recursively.
// Returns 0 for negative inputs or inputs > 20 (overflow prevention).
func RecursiveFactorial(nb int) int {
	if nb < 0 || nb > 20 {
		return 0
	}
	if nb <= 1 {
		return 1
	}
	return nb * RecursiveFactorial(nb-1)
}
