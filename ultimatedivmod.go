package piscine

func UltimateDivMod(a *int, b *int) {
	y := *a / *b
	x := *a % *b
	*a = y
	*b = x
}
