package piscine

// Sqrt returns the square root of a non-negative integer if it is a perfect square.
// Returns 0 if the number is not a perfect square.
func Sqrt(nb int) int {
	for i := 1; i <= nb; i++ {
		if nb/i == i && nb%i == 0 {
			return i
		}
	}
	return 0
}
