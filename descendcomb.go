package piscine

import "github.com/01-edu/z01"

// DescendComb prints all unique two-digit combinations in descending order,
// separated by commas and spaces, ending with the highest combination.
func DescendComb() {
	for i := 99; i >= 0; i-- {
		for z := i - 1; z >= 0; z-- {
			if i == 99 && z == 98 {
				out := []rune{rune(i/10 + '0'), rune(i%10 + '0'), ' ', rune(z/10 + '0'), rune(z%10 + '0')}
				for m := 0; m < len(out); m++ {
					z01.PrintRune(out[m])
				}
			} else {
				out := []rune{',', ' ', rune(i/10 + '0'), rune(i%10 + '0'), ' ', rune(z/10 + '0'), rune(z%10 + '0')}
				for m := 0; m < len(out); m++ {
					z01.PrintRune(out[m])
				}
			}
		}
	}
}
