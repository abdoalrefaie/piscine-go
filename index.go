package piscine

func Index(s string, toFind string) int {
	check := 0
	index := 0
OuterLoop:
	for i, r := range s {
		for _, m := range toFind {
			check++
			if m == r && check == 1 {
				index = i
				continue OuterLoop
			} else if m == r && check > 1 && index != i {
				continue OuterLoop
			} else {
				return -1
			}
		}
		check = 0
	}
	return -1
}
