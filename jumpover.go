package piscine

import "github.com/01-edu/z01"

func JumpOver(str string) string {
	for i, v := range str {
		if (i+1)%3 == 0 {
			z01.PrintRune(v)
		}
	}
	return "\n"
}
