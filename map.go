package piscine

func Map(f func(int) bool, a []int) []bool {
	m := []bool{}
	for i := 0; i < len(a); i++ {
		m = append(m, f(a[i]))
	}
	return m
}
