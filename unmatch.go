package piscine

func Unmatch(a []int) int {
	out := -1
	count := 0
	for i := 0; i < len(a); i++ {
		count = 0
		for z := 0; z < len(a); z++ {
			if i == z {
				continue
			} else {
				if a[i] == a[z] {
					count++
				}
				if z == len(a)-1 && count%2 == 0 {

					out := a[i]
					return out
				}
			}
		}
	}
	return out
}
