package main

import "github.com/01-edu/z01"

// printalphabet prints the alphabet in lowercase from 'a' to 'z'.
func main() {
	for r := 'a'; r <= 'z'; r++ {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
