package piscine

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
