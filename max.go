package piscine

// Max returns the largest integer in a slice.
// Returns 0 for an empty slice.
func Max(a []int) int {
	max := 0
	for i := 0; i < len(a); i++ {
		if max < a[i] {
			max = a[i]
		}
	}
	return max
}
