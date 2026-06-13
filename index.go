package piscine

// Index returns the index of the first occurrence of toFind in s.
// Returns 0 if toFind is empty, or -1 if not found.
func Index(s string, toFind string) int {
	x := 0
	y := 0
	check := 0
	index := -1
	innerloop := 0
	if toFind == "" {
		return 0
	}
	for i, r := range s {
		x++
		for z, m := range toFind {
			if y <= z {
				y++
			}
			if m == r && innerloop == z && check == 0 {
				innerloop++
				index = i
				check = 1
				break
			} else if m == r && innerloop == z {
				innerloop++
				break
			} else if m != r && innerloop == z {
				index = -1
				check = 0
				innerloop = 0
			}
		}
	}

	if index+y > x {
		return -1
	}
	if index >= 0 {
		return index
	}
	return -1
}
