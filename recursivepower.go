package piscine

// RecursivePower computes nb raised to the power using recursion.
// Returns 0 for negative powers.
func RecursivePower(nb int, power int) int {
	if power < 0 {
		return 0
	}

	if power == 0 {
		return 1
	}

	return nb * RecursivePower(nb, power-1)
}
