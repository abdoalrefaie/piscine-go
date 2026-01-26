package piscine

func Index(s string, toFind string) int {
	check := 0
	index := -1
	innerloop := 0
	if toFind == "" {
		return 0
	}
	for i, r := range s {
		for z, m := range toFind {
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
	if index >= 0 {
		return index
	}
	return -1
}
