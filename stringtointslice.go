package piscine

func StringToIntSlice(str string) []int {
	if str == "" {
		return []int(nil)
	}
	out := []int{}
	for _, v := range str {
		out = append(out, int(v))
	}
	return out
}
