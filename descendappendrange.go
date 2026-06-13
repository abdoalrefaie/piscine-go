package piscine

// DescendAppendRange returns a slice of integers from max down to min+1.
// Returns an empty slice if max <= min.
func DescendAppendRange(max, min int) []int {
	out := []int{}
	for i := max; i > min; i-- {
		out = append(out, i)
	}
	return out
}
