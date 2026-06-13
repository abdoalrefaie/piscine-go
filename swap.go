package piscine

// Swap exchanges the values of two integers using pointers.
func Swap(a *int, b *int) {
	*a, *b = *b, *a
}
