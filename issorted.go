package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	out := true
	up := false
	for i := 0; i < len(a)-1; i++ {
		if f(a[0], a[1]) < 0 && i == 0 {
			up = true
		}
		if f(a[i], a[i+1]) > 0 && up == true && i != 0 {
			out = false
			return out
		} else if f(a[i], a[i+1]) < 0 && up == false && i != 0 {
			out = false
			return out
		}
	}
	return out
}
