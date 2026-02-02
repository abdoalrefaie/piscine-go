package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	out := true
	for i := 0; i < len(a)-2; i++ {
		if f(a[i], a[i+1]) > 0 {
			out = false
			return out
		}
	}
	return out
}
