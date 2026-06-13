package piscine

// SplitWhiteSpaces splits a string by whitespace characters (space, newline, tab)
// and returns a slice of non-empty substrings.
func SplitWhiteSpaces(s string) []string {
	out := []string{}
	if s == "" {
		return out
	}
	count := 0
	space := false
	for i, v := range s {
		if i == 0 {
			out = append(out, "")
		}
		if v != ' ' && v != '\n' && v != '\t' {
			out[count] = out[count] + string(v)
			space = false
		} else if !space {
			count++
			out = append(out, "")
			space = true
		}
	}
	out1 := []string{}
	for i := 0; i < len(out); i++ {
		if out[i] != "" {
			out1 = append(out1, out[i])
		}
	}

	return out1
}
