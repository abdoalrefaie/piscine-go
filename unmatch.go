package piscine

// Unmatch finds the first integer that appears an odd number of times in a slice.
// Returns -1 if all integers appear an even number of times.
func Unmatch(a []int) int {
	for i := 0; i < len(a); i++ {
		count := 0
		for z := 0; z < len(a); z++ {
			if i == z {
				continue
			}
			if a[i] == a[z] {
				count++
			}
			if z == len(a)-1 && count%2 == 0 {
				return a[i]
			}
		}
	}
	return -1
}
