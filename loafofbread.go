package piscine

func LoafOfBread(str string) string {
	str1 := ""
	for _, v := range str {
		if v != ' ' {
			str1 = str1 + string(v)
		}
	}
	if len(str1) < 5 {
		return "Invalid Output\n"
	}
	str2 := ""
	for i, v := range str1 {
		// fmt.Println(i)
		if (i+1)%6 == 0 && i != 0 {
			str2 = str2 + " "
		} else {
			str2 = str2 + string(v)
		}
	}
	str2 = str2 + "\n"
	return str2
}
