package piscine

func DivMod(a int, b int, div *int, mod *int) {
	y := a / b
	x := a % b
	*div = y
	*mod = x
}
