package piscine

func Capitalize(s string) string {
	arr := []byte(s)
	length := len(arr)
	out := []byte{}
	// stword := 0
	firstword := 0

	for i := 0; i < length; i++ {
		if (arr[i] >= 97 && arr[i] <= 122) || (arr[i] >= 65 && arr[i] <= 90) || (arr[i] >= 48 && arr[i] <= 57) {
			if (arr[i] >= 97 && arr[i] <= 122) && firstword == 0 {
				out = append(out, arr[i]-32)
				firstword = 1
			} else if ((arr[i] >= 65 && arr[i] <= 90) || (arr[i] >= 48 && arr[i] <= 57)) && firstword == 0 {
				out = append(out, arr[i])
				firstword = 1
			} else if (arr[i] >= 65 && arr[i] <= 90) && firstword == 1 {
				out = append(out, arr[i]+32)
			} else {
				out = append(out, arr[i])
			}
		} else {
			out = append(out, arr[i])
			firstword = 0
		}
	}
	out1 := string(out)
	return out1
}
