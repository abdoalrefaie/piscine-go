package main

import (
	"os"

	"github.com/01-edu/z01"
)

// printStr prints a string followed by a newline.
func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

// isEven returns true if the number is even.
func isEven(nbr int) bool {
	return nbr%2 == 0
}

func main() {
	if isEven(len(os.Args)) {
		printStr("I have an even number of arguments")
	} else {
		printStr("I have an odd number of arguments")
	}
}
