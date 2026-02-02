package piscine

import "github.com/01-edu/z01"

func PrintNbr(x int) {
	z01.PrintRune(rune(x) + 48)
}

func ForEach(f func(int), a []int) {
	for i := 0; i < len(a); i++ {
		PrintNbr(a[i])
	}
}
