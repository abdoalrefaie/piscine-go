package piscine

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
		} else if space == false {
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

/* func SplitWhiteSpaces(s string) []string {
	str := []byte{}
	out := []string{}
	for _, v := range s {
		if (v == ' ' || v == '\n' || v == '\t') && len(str) != 0 {
			out = append(out, string(str))
			str = []byte{}
			continue
		} else {
			str = append(str, byte(v))
		}
		if v == ' ' || v == '\n' || v == '\t' {
			continue
		}
	}
	if len(str) != 0 {
		out = append(out, string(str))
	}
	return out
} */
