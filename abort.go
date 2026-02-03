package piscine

func Abort(a, b, c, d, e int) int {
	m := []int{a, b, c, d, e}
	for z := 0; z < len(m); z++ {
		for i := 0; i < len(m)-1; i++ {
			if m[i] > m[i+1] {
				m[i], m[i+1] = m[i+1], m[i]
			}
		}
	}
	return m[2]
}
