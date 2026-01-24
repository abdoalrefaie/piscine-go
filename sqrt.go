package piscine

func Sqrt(nb int) int {
	out := 0
	for i := 1; i <= nb; i++ {
		if nb/i == i && nb%i == 0 {
			out = i
			break
		} else {
			out = 0
		}
	}
	return out
}
