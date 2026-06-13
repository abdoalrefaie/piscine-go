package piscine

// IsSorted checks if a slice is sorted according to the comparison function f.
// f returns a negative number if a < b, positive if a > b, and 0 if equal.
func IsSorted(f func(a, b int) int, a []int) bool {
	if len(a) < 2 {
		return true
	}
	ascending := f(a[0], a[1]) <= 0
	for i := 0; i < len(a)-1; i++ {
		cmp := f(a[i], a[i+1])
		if ascending && cmp > 0 {
			return false
		}
		if !ascending && cmp < 0 {
			return false
		}
	}
	return true
}
