package piscine

func ActiveBits(n int) int {
	if n == 0 {
		return 0
	} else if n == 1 {
		return 1
	}
	out := n
	bi := []int{}
	for {
		bi = append(bi, out%2)
		out = out / 2
		if out == 0 {
			break
		}
	}
	counter := 0
	for i := 0; i < len(bi); i++ {
		if bi[i] == 1 {
			counter++
		}
	}
	return counter
}
