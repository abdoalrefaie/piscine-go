package piscine

func SplitWhiteSpaces(s string) []string {
	str := []byte{}
	out := []string{}
	for _, v := range s {
		if (v == ' ' || v == '\n' || v == '\t') && (len(str) != 0) {
			out = append(out, string(str))
			str = []byte{}
			continue
		}
		if v == ' ' || v == '\n' || v == '\t' {
			continue
		}
		str = append(str, byte(v))
	}
	out = append(out, string(str))
	return out
}
