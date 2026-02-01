package main   // بدل package point

import "github.com/01-edu/z01"

type point struct { // Uppercase → public للchecker
	x int
	y int
}

func setPoint(ptr *point) { // Uppercase → public للchecker
	ptr.x = 42
	ptr.y = 21
	ptr1 := ptr.x/10 + 48
	ptrx2 := 2 + 48
	ptr2 := ptr.y/10 + 48
	ptry2 := 1 + 48
	
	z01.PrintRune('x')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(rune(ptr1))
	z01.PrintRune(rune(ptrx2))
	z01.PrintRune(',')
	z01.PrintRune(' ')
	z01.PrintRune('y')
	z01.PrintRune('=')
	z01.PrintRune(rune(ptr2))
	z01.PrintRune(rune(ptry2))
}

func main() {
	points := &point{}
	setPoint(points)
}
