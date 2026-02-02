package piscine

func PrintNbr(x int) {
	print(x)
}

func ForEach(f func(int), a []int) {
	for i := 0; i < len(a); i++ {
		PrintNbr(a[i])
	}
}
