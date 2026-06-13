package piscine

// UltimateDivMod divides the value at a by the value at b, storing the quotient in a
// and the remainder in b. Both are done using pointer dereferencing.
func UltimateDivMod(a *int, b *int) {
	y := *a / *b
	x := *a % *b
	*a = y
	*b = x
}
