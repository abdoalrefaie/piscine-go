package piscine

// IsPrime checks if a number is prime. Returns false for numbers <= 1.
// Uses trial division up to nb/2 for odd numbers.
func IsPrime(nb int) bool {
	if nb <= 1 {
		return false
	}
	if nb == 2 {
		return true
	}
	if nb%2 == 0 {
		return false
	}
	for i := 3; i*i <= nb; i += 2 {
		if nb%i == 0 {
			return false
		}
	}
	return true
}
