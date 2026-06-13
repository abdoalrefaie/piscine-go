package piscine

// CountIf returns the number of elements in the slice for which the function f returns true.
func CountIf(f func(string) bool, tab []string) int {
	count := 0
	for i := 0; i < len(tab); i++ {
		if f(tab[i]) {
			count++
		}
	}
	return count
}
