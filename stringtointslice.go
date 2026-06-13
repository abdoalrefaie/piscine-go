package piscine

// StringToIntSlice converts each character of a string to its corresponding
// integer rune value and returns them as a slice.
func StringToIntSlice(str string) []int {
	if str == "" {
		return nil
	}
	out := []int{}
	for _, v := range str {
		out = append(out, int(v))
	}
	return out
}
