package piscine

func NRune(s string, n int) rune {
	count := 0
	out := ' '
	for _, r := range s {
		count ++
		if count == n {
			out = r 
		}
	}
	if out == ' '{
		return 0
	}
	return out 
}
