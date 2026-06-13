package piscine

// Join concatenates the elements of a string slice with the specified separator.
func Join(strs []string, sep string) string {
	out := ""
	for i := 0; i < len(strs); i++ {
		if i != len(strs)-1 {
			out = out + strs[i] + sep
		} else {
			out = out + strs[i]
		}
	}
	return out
}
