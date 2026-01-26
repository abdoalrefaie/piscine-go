package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	i := 0
	num := 0
	out := []byte{}
	if n == 0 {
		z01.PrintRune(rune(0) + 48)
	} else {
		for {
			i++
			num = n % 10
			n = n / 10
			if num == 0 && n/10 == 0 {
				break
			}
			out = append(out, byte(num)+48)
		}

		length := len(out)
		z := 0
		check := 0

		for {
			if out[z] > out[z+1] {
				out[z], out[z+1] = out[z+1], out[z]
				check = 1
			}
			z++
			if z == length-1 && check == 1 {
				z = 0
				check = 0
			}
			if z == length-1 && check == 0 {
				break
			}
		}
		for r := 0; r < length; r++ {
			z01.PrintRune(rune(out[r]))
		}
	}
}
