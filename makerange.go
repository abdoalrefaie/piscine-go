package piscine

// MakeRange returns a slice of integers from min to max-1.
// Returns an empty slice if min >= max.
func MakeRange(min, max int) []int {
	if min >= max {
		return []int{}
	}
	outrang := make([]int, max-min)
	for i := 0; i < max-min; i++ {
		outrang[i] = min + i
	}
	return outrang
}
