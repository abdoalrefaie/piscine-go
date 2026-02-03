package piscine

func Unmatch(a []int) int {
	out := -1
	for i := 0; i < len(a); i++ {
		for z := 0; z < len(a); z++ {
			if i == z {
				continue
			} else {
				if a[i] == a[z] {
					break
				} else if a[i] != a[z] && z == len(a)-1 {

					out := a[i]
					return out
				}
			}
		}
	}
	return out
}
