package main

import (
	"os"
<<<<<<< HEAD
=======

>>>>>>> 5179dcc8b2a8fc6fb298557acfd0504bf980fc5f
	"github.com/01-edu/z01"
)

func main() {
	args := os.Args
	out := []byte(args[0])
	filename := 0
	for i := len(out) - 1; i >= 0; i-- {
		if out[i] == '\\' {
			filename = i
			break
		}
	}
	for z := filename + 1; z < len(out); z++ {
		if out[z] == '.' {
			break
		}
		z01.PrintRune(rune(out[z]))
	}
}
