package piscine

func RockAndRoll(n int) string {
	out := ""
	if n < 0 {
		out = "error: number is negative"
	} else if n%2 == 0 && n%3 == 0 {
		out = "rock and roll"
	} else if n%2 == 0 {
		out = "rock"
	} else if n%3 == 0 {
		out = "roll"
	} else {
		out = "error: non divisible"
	}
	return out
}
