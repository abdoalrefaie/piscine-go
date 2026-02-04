package piscine

func ReverseMenuIndex(menu []string) []string {
	out := make([]string, len(menu))
	count := 0
	for i := len(menu) - 1; i >= 0; i-- {
		out[count] = menu[i]
		count++
	}
	return out
}
