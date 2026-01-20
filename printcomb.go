package piscine

import "github.com/01-edu/z01" 

func PrintComb() {
	for i := 48; i <= 57; i++ {
		for j := 48; j <= 57; j++ {
			for l := 48; l <= 57; l++ {
				if i < j && i < l && j < l {
					z01.PrintRune(rune(i))
					z01.PrintRune(rune(j))
					z01.PrintRune(rune(l))
					if i != 55 && l != 56 && j != 57 {
						z01.PrintRune(44)
						z01.PrintRune(32)
					}
				}
			}
		}
	}
}
