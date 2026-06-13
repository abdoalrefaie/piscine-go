package piscine

// Compact removes all zero-value (empty string) elements from a slice in-place
// and returns the number of remaining elements.
func Compact(ptr *[]string) int {
	count := 0
	m := *ptr
	*ptr = []string{}
	for _, v := range m {
		if v != "" {
			count++
			*ptr = append(*ptr, v)
		}
	}
	return count
}
