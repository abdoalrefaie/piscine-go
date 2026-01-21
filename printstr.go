package piscine

import "github.com/01-edu/z01"

func PrintStr(s string) {
	y := []byte(s)
	length := len(y)
	for i := 0; i < length; i++ {
		z01.PrintRune(rune(y[i]))
	}
}
