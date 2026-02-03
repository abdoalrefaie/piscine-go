package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	count := 0
	out := []string{}
	var m string
	out = append(out, m)
	for _, r := range str {
		if len(out[count]) == 0 {
			out = append(out, m)
		}
		// out[count] = string(' ')
		if r != ' ' {
			out[count] = out[count] + string(r)
		} else if r == ' ' {
			count++
		}
	}
	//fmt.Println(out)
	cburger := 0
	cwater := 0
	ccarrot := 0
	ccoffee := 0
	cchips := 0
	for _, r := range out {
		switch r {
		case "Burger":
			cburger++
		case "Water":
			cwater++
		case "Carrot":
			ccarrot++
		case "Coffee":
			ccoffee++
		case "Chips":
			cchips++
		}
	}

	out1 := map[string]int{
		"Burger": cburger,
		"Water":  cwater,
		"Carrot": ccarrot,
		"Coffee": ccoffee,
		"Chips":  cchips,
	}
	return out1
}
