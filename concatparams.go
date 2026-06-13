package piscine

// ConcatParams joins a slice of strings with newline separators
// and returns the resulting string.
func ConcatParams(args []string) string {
	total := 0
	for i := 0; i < len(args); i++ {
		total = total + len(args[i])
	}
	count := 0
	out := make([]byte, total+len(args)-1)
	for i := 0; i < len(args); i++ {
		m := []byte(args[i])
		for z := 0; z < len(m); z++ {
			out[count] = m[z]
			count++
		}
		if i != len(args)-1 {
			out[count] = '\n'
		}
		count++
	}
	return string(out)
}
