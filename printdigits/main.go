package main

import "github.com/01-edu/z01"

// printdigits prints the digits from '0' to '9'.
func main() {
	for i := '0'; i <= '9'; i++ {
		z01.PrintRune(i)
	}
	z01.PrintRune('\n')
}
