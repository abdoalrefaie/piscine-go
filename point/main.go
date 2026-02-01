package main

import "github.com/01-edu/z01"

type point struct {
	x int
	y int
}

// 2. Function that takes a pointer to modify the original struct
func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

// Helper function to print integers (needed because standard print functions are often restricted)
func printNum(n int) {
	if n >= 10 {
		printNum(n / 10)
	}
	z01.PrintRune(rune('0' + n%10))
}

func main() {
	points := &point{}
	setPoint(points)

	// Output: x = 42, y = 21
	z01.PrintRune('x')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')
	printNum(points.x)
	z01.PrintRune(',')
	z01.PrintRune(' ')
	z01.PrintRune('y')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')
	printNum(points.y)
	z01.PrintRune('\n')
}
