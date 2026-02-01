package main

import (
	"fmt"
)

type ptr1 struct {
		x int
		y int
	}

func setPoint(ptr *int) ptr1 {
	points := ptr1{x: 42, y: 21} 
	return points
}

func main() {
	l := 5
	point := &l
	points := setPoint(point)

	fmt.Printf("x = %d, y = %d\n",points.x, points.y)
}