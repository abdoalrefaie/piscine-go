package piscine

func RockAndRoll(n int) string {
	out := ""
	if n < 0 {
		out = "error: number is negative\n"
	} else if n%2 == 0 && n%3 == 0 {
		out = "rock and roll\n"
	} else if n%2 == 0 {
		out = "rock\n"
	} else if n%3 == 0 {
		out = "roll\n"
	} else {
		out = "error: non divisible\n"
	}
	return out
}
