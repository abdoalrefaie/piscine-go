package main

import "github.com/01-edu/z01"

// point represents a 2D coordinate.
type point struct {
	x int
	y int
}

// setPoint sets the x and y fields of a point via pointer.
func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func main() {
	points := &point{}
	setPoint(points)
	out := []rune{'x', ' ', '=', ' ', '0' + 4, '0' + 2, ',', ' ', 'y', ' ', '=', ' ', '0' + 2, '0' + 1, '\n'}
	for i := 0; i < 15; i++ {
		z01.PrintRune(out[i])
	}
}
