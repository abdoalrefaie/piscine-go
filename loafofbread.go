package piscine

func LoafOfBread(str string) string {
	//str1 := ""
	/*for _, v := range str {
		if v != ' ' {
			str1 = str1 + string(v)
		}
	}*/
	if str == " " || str == "" {
		return "\n"
	}
	if len(str) < 5 {
		return "Invalid Output\n"
	}
	str2 := ""
	count := 0
	for i, v := range str {
		// fmt.Println(i)
		if i == 0 && v == ' ' {
			continue
		}
		if (count+1)%6 != 0 && i != 0 && v == ' ' {
			continue
		}
		if (count+1)%6 == 0 && i != 0 && i != len(str)-1 {
			str2 = str2 + " "
		} else if (count+1)%6 == 0 && i != 0 && i == len(str)-1 {
			str2 = str2
		} else {
			str2 = str2 + string(v)
		}
		count++
	}
	str2 = str2 + "\n"
	return str2
}
