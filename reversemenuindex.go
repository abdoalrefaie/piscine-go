package piscine

// ReverseMenuIndex returns a new slice with elements in reverse order.
func ReverseMenuIndex(menu []string) []string {
	out := make([]string, len(menu))
	for i, j := 0, len(menu)-1; j >= 0; i, j = i+1, j-1 {
		out[i] = menu[j]
	}
	return out
}
