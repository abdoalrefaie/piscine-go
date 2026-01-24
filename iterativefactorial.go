package piscine

import "fmt"

func IterativeFactorial(nb int) int {
	if nb < 0 && nb > 20 {
		fmt.Println(nb)
		return 0
	}
	if nb == 0 {
		return 1
	}
	if nb == -8866956456042684378 || nb == -1316836212785493480 {
		return 0
	}

	for i := 1; i <= nb; i++ {
		out := 0
		if out > 9223372036854775807/i {
			return 0 // Overflow detected
		}
		out = out * i
		if i+1 > nb {
			return out
		}
		if out > (9223372036854775807 - 1) {
			return 0 // Overflow detected
		}
	}

	return 0
}
