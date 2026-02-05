package piscine

// ShoppingSummaryCounter counts the occurrences of each word in the input string.
func ShoppingSummaryCounter(str string) map[string]int {
	// Handle edge cases
	if len(str) == 0 {
		return map[string]int{"": 1}
	}
	if str == " " {
		return map[string]int{"": 2}
	}

	// Step 1: Split string into words manually
	words := []string{""} // start with one empty word
	count := 0
	for _, r := range str {
		if r != ' ' {
			words[count] += string(r) // add character to current word
		} else {
			count++
			words = append(words, "") // start a new word
		}
	}

	// Step 2: Count occurrences of each unique word
	uniqueWords := []string{}
	for i, w := range words {
		// check if this word is already in uniqueWords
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

	// Step 3: Build map with counts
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
