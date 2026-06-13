package piscine

// AppendRange returns a slice containing all integers from min to max-1.
// Returns an empty slice if min >= max.
func AppendRange(min, max int) []int {
	if min >= max {
		return nil
	}
	out := make([]int, max-min)
	for i := min; i < max; i++ {
		out[i-min] = i
	}
	return out
}
