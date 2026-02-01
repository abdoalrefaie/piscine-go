package main // بدل package point

import (
	//"fmt"
	"github.com/01-edu/z01"
)

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func main() {
	points := &point{}
	setPoint(points)
	ptr1 := points.x/10 + 48
	ptrx2 := 2 + 48
	ptr2 := points.y/10 + 48
	ptry2 := 1 + 48
	f := []rune{'x', ' ', '=', ' ', rune(ptr1), rune(ptrx2), ',', ' ', 'y', ' ', '=', ' ', rune(ptr2), rune(ptry2)}
	for i := 0; i < len(f); i++ {
		z01.PrintRune(f[i])
	}
}
