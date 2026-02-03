package piscine

func Unmatch(a []int) int {
	out := -1
	for i := 0; i < len(a); i++ {
		for z := 0; z <= len(a); z++ {
			if a[i] == a[z] {
				continue
			} else if a[i] != a[z] && z == len(a)-1 {
				out := a[z]
				return out
			}
		}
	}
	return out
}
