package piscine

// Map applies the function f to each element in the integer slice
// and returns a slice of boolean results.
func Map(f func(int) bool, a []int) []bool {
	m := []bool{}
	for i := 0; i < len(a); i++ {
		m = append(m, f(a[i]))
	}
	return m
}
