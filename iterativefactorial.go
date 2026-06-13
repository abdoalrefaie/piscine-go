package piscine

// IterativeFactorial computes the factorial of a non-negative integer iteratively.
// Returns 0 for negative inputs or inputs > 20 (overflow prevention).
func IterativeFactorial(nb int) int {
	if nb < 0 || nb > 20 {
		return 0
	}
	out := 1
	for i := 2; i <= nb; i++ {
		out = out * i
	}
	return out
}
