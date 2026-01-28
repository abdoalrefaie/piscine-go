package piscine

func AppendRange(min, max int) []int {
	outrang := []int{}
	if min >= max {
		return outrang
	}
	for i := min; i < max; i++ {
		outrang = append(outrang, i)
	}
	return outrang
}
