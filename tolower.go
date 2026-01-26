package piscine

func ToLower(s string) string {
	arr := []byte(s)
	length := len(arr)
	out := []byte{}
	for i := 0; i < length; i++ {
		if arr[i] >= 65 && arr[i] <= 90 {
			out = append(out, arr[i]+32)
		} else {
			out = append(out, arr[i])
		}
	}
	out1 := string(out)
	return out1
}
