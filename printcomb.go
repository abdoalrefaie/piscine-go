package piscine

import "fmt"

func PrintComb() {
	for i := 0; i < 10; i++ {
		for j := 0; j < 10; j++ {
			for l := 0; l < 10; l++ {
				if i < j && i < l && j < l {
					fmt.Print(i)
					fmt.Print(j)
					fmt.Print(l)
					if i != 7 && l != 8 && j != 9 {
						fmt.Print(", ")
					}
				}
			}
		}
	}
}
