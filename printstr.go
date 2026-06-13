package piscine

import "github.com/01-edu/z01"

// PrintStr prints each character of a string using z01.PrintRune.
func PrintStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}
