package piscine

func IterativeFactorial(nb int) int {
	out := 1
	if nb <= 0 {
		return 0
	}

	for i := nb; i >= 1; i-- {
		out = out * i
	}
	return out
}
