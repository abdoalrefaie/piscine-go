package piscine

func Concat(str1 string, str2 string) string {
	arr1 := []byte(str1)
	arr2 := []byte(str2)
	lenghth := len(arr2)
	for i := 0; i < lenghth; i++ {
		arr1 = append(arr1, arr2[i])
	}
	out := string(arr1)
	return out
}
