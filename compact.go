package piscine

func Compact(ptr *[]string) int {
	count := 0
	m := *ptr
	*ptr = []string{}
	for _, V := range m {
		if V != "" {
			count++
			*ptr = append(*ptr, V)
		}
	}
	return count
}
