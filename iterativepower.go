package piscine

// IterativePower computes nb raised to the power using iteration.
// Returns 0 for negative powers.
func IterativePower(nb int, power int) int {
	if power < 0 {
		return 0
	}
	out := 1
	for i := 1; i <= power; i++ {
		out = nb * out
	}
	return out
}
