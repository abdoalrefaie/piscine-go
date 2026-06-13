package piscine

// Fibonacci returns the Fibonacci number at the given index using recursion.
// Returns -1 for negative indices. Base cases: F(0)=0, F(1)=1.
func Fibonacci(index int) int {
	if index < 0 {
		return -1
	}

	if index <= 1 {
		return index
	} else {
		return Fibonacci(index-1) + Fibonacci(index-2)
	}
}
