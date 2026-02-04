package piscine

func ActiveBits(n int) int {
	out := n
	bi := []int{}
	for {
		bi = append(bi, out%2)
		out = out/2
		if out == 0{
			break
		}
	}
	counter := 0
	for i:=0 ; i < len(bi); i++{
		if bi[i] == 1 {
			counter++
		}
	}
	return counter
}