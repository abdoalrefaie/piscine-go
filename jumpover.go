package piscine

// JumpOver returns a string containing every third character of the input,
// followed by a newline.
func JumpOver(str string) string {
	out := ""
	for i, v := range str {
		if (i+1)%3 == 0 {
			out = out + string(v)
		}
	}
	out = out + "\n"
	return out
}
