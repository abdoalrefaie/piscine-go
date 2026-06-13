package piscine

import "github.com/01-edu/z01"

// PrintNbrInOrder prints the digits of a non-negative integer in ascending order.
// For example, 321 becomes "123". 0 prints as "0".
func PrintNbrInOrder(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	out := []byte{}
	for {
		num := byte(n%10) + '0'
		out = append(out, num)
		n = n / 10
		if n == 0 {
			break
		}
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
