package piscine

func StringToIntSlice(str string) []int {
	out := []int{}
	for _, v := range str {
		out = append(out, int(v))
	}
	return out
}
