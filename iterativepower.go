package piscine

func IterativePower(nb int, power int) int {
	if power < 0 || nb == 0 {
		return 0
	} else if power == 0 && nb != 0 {
		return 1
	}
	out := 1
	for i := 1; i <= power; i++ {
		out = nb * out
	}

	return out
}
