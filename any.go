package piscine

func Any(f func(string) bool, a []string) bool {
	out := false
	for _, v := range a {
		m := f(v)
		if m == true {
			return m
		}
	}
	return out
}
