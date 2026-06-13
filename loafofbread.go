package piscine

import "fmt"

func LoafOfBread(str string) string {
	count := 0
	str2 := ""
	for _, v := range str {
		if v != ' ' && (count+1)%6 != 0 {
			str2 = str2 + string(v)
			count++
		} else if v != ' ' && (count+1)%6 == 0 {
			str2 = str2
			count++
		} else if v == ' ' && (count+1)%6 == 0 {
			str2 = str2 + string(v)
			count++
		}
	}
	fmt.Println(str2)
	str3 := ""
	for i, v := range str2 {
		if (i+1)%5 == 0 {
			str3 = str3 + string(v)
			str3 = str3 + " "
		} else if (i+1)%5 != 0 {
			str3 = str3 + string(v)
		}
	}
	str3 = str3 + "\n"
	return str3
}
