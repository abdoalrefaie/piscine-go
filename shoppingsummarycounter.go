package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	result := make(map[string]int)
	word := ""

	for i := 0; i < len(str); i++ {
		if str[i] != ' ' {
			word += string(str[i])
		} else if word != "" {
			result[word]++
			word = ""
		}
	}

	// آخر كلمة (لو موجودة)
	if word != "" {
		result[word]++
	}

	return result
}


/*
package piscine

import "fmt"

func ShoppingSummaryCounter(str string) map[string]int {
	count := 0
	out := []string{}
	var m string
	out = append(out, m)
	for _, r := range str {
		if len(out[count]) == 0 {
			out = append(out, m)
		}

		if r != ' ' {
			out[count] = out[count] + string(r)
		} else if r == ' ' {
			count++
		}
	}
	fmt.Println(out)
	bindex := []string{}
	for i := 0; i < len(out); i++ {
		if i == len(out)-1 && out[i] == "" {
			break
		} else {
			bindex = append(bindex, out[i])
		}
	}
	fmt.Println(bindex)
	element := []int{}
	index := []string{}
	// dont := []string{}
	// dont = append(dont,out[0])
	// check := 0
	index = append(index, out[0])
	for i := 1; i < len(out); i++ {

		if i == len(out)-1 && out[i] == "" {
			break
		}
		for z := i - 1; z >= 0; z-- {
			if out[z] == out[i] {
				break
			} else if z == 0 {
				index = append(index, out[i])
			}
		}
	}
	fmt.Println(index)
	for i := 0; i < len(index); i++ {
		element = append(element, 0)
		for z := 0; z < len(out); z++ {
			if out[z] == index[i] {
				element[i]++
			}
		}
	}

	out1 := make(map[string]int)
	for i := 0; i < len(index); i++ {
		out1[index[i]] = element[i]
	}
	return out1
}
*/