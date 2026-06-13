package main

import "fmt"

// pointerstotest demonstrates multi-level pointer manipulation
// and parallel assignment with pointers.
func main() {
	x := 5
	xx := &x
	y := 3
	yy := &y
	yyy := &yy
	z := 6
	zz := &z
	change(xx, yyy, zz)
	fmt.Println(**yyy)
	fmt.Println(*xx, *yy)
	fmt.Println(*xx)
	fmt.Println(*yy)
	fmt.Println(x)
	fmt.Println(y)
}

// change performs a circular swap using multi-level pointers.
func change(xx *int, yyy **int, zz *int) {
	*xx, **yyy, *zz = **yyy, *zz, *xx
	fmt.Println(*xx, **yyy)
}