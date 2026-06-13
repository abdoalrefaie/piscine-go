package main

import "github.com/01-edu/z01"

// printreversealphabet prints the alphabet in lowercase from 'z' to 'a'.
func main() {
	for r := 'z'; r >= 'a'; r-- {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
