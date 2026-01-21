package piscine

func Swap(a *int, b *int) {
	y := *a
	x := *b
	*b = y
	*a = x
}
