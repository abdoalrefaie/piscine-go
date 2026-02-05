package piscine

func DescendAppendRange(max, min int) []int {
	out := []int{}
	for i := max; i > min; i-- {
		out = append(out, i)
	}
	return out
}
