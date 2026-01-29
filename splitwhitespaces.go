package piscine

func SplitWhiteSpaces(s string) []string {
	str := []byte{}
	out := []string{}
	for _, v := range s {
		if v == ' ' || v == '\n' || v == '\t' {
			out = append(out, string(str))
			str = []byte{}
			continue
		}
		str = append(str, byte(v))
	}
	out = append(out, string(str))
	return out
}
