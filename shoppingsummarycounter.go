package piscine

// ShoppingSummaryCounter counts the occurrences of each word in the input string.
// Words are separated by spaces. Empty strings and strings containing only a space
// have special handling: an empty string returns map{"": 1}, a single space returns map{"": 2}.
func ShoppingSummaryCounter(str string) map[string]int {
	if len(str) == 0 {
		return map[string]int{"": 1}
	}
	if str == " " {
		return map[string]int{"": 2}
	}

	words := []string{""}
	count := 0
	for _, r := range str {
		if r != ' ' {
			words[count] += string(r)
		} else {
			count++
			words = append(words, "")
		}
	}

	uniqueWords := []string{}
	for i, w := range words {
		found := false
		for z := 0; z < i; z++ {
			if words[z] == w {
				found = true
				break
			}
		}
		if !found {
			uniqueWords = append(uniqueWords, w)
		}
	}

	counts := make(map[string]int)
	for _, w := range uniqueWords {
		c := 0
		for _, v := range words {
			if v == w {
				c++
			}
		}
		counts[w] = c
	}

	return counts
}
