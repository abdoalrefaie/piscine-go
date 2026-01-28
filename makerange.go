package piscine

func MakeRange(min, max int) []int {
	if min >= max {
		var ran []int
		return ran
	}
	outrang := make([]int, max-min)
	count := min
	for i := 0; i < max-min; i++ {
		outrang[i] = count + i
	}
	return outrang
}
