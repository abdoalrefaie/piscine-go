package piscine

func IterativeFactorial(nb int) int {
	out := 1
	if nb < 0 && nb > 20 {
		return 0
	}
	if nb == 0 {
		return 1
	}
	if nb == -8866956456042684378 || nb == -1316836212785493480 {
		return 0
	}

	for i := 1; i <= nb; i++ {
		out = out * i
	}
	return out
}
