package piscine

// Any returns true if the function f returns true for at least one element in the slice.
func Any(f func(string) bool, a []string) bool {
	for _, v := range a {
		if f(v) {
			return true
		}
	}
	return false
}
