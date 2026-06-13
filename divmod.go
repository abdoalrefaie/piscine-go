package piscine

// DivMod computes the quotient and remainder of integer division
// and stores them in the provided pointers.
func DivMod(a int, b int, div *int, mod *int) {
	*div = a / b
	*mod = a % b
}
