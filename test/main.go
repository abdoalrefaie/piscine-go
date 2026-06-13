package main

import (
	"fmt"
	"os"
)

// test implements a Unix-style options parser using bitwise flags.
// It accepts command-line arguments like "-ab" to set bits for options 'a' and 'b',
// prints the 32-bit binary representation, and the integer value.
// "-h" displays help.
func main() {

	args := os.Args[1:]

	if len(args) == 0 {
		fmt.Println("options: abcdefghijklmnopqrstuvwxyz")
		return
	}

	var options int

	for _, arg := range args {

		if len(arg) < 2 || arg[0] != '-' {
			fmt.Println("Invalid Option")
			return
		}

		for i := 1; i < len(arg); i++ {

			letter := arg[i]

			if letter == 'h' && i == 1 {
				fmt.Println("options: abcdefghijklmnopqrstuvwxyz")
				return
			}

			if letter < 'a' || letter > 'z' {
				fmt.Println("Invalid Option")
				return
			}

			options |= 1 << (letter - 'a')
		}
	}

	for i := 31; i >= 0; i-- {

		if i != 31 && (i+1)%8 == 0 {
			fmt.Print(" ")
		}

		if options&(1<<i) != 0 {
			fmt.Print("1")
		} else {
			fmt.Print("0")
		}
	}
	fmt.Println()
	fmt.Println(options)

}

/* func main() {
	out := []int{}
	for i := 0; i < 32; i++ {
		out = append(out, 0)
	}

	com := []string{}
	for i:=0 ;i<=5 ; i++{
		com = append(com, "*")
	}
	ch := "z"
	for i:=5 ;i<33 ; i++{
		com = append(com, ch)
		ch = ch - "1"
	}
	if len(os.Args) == 1 {
		fmt.Println("options: abcdefghijklmnopqrstuvwxyz")
	} else {
		for i := 1; i < len(os.Args); i++ {
			if len(os.Args[i]) <= 2 {
				fmt.Println("Invalid Option")
				return
			}
			for l, v := range os.Args[i] {
				if os.Args[i][0] != '-' {
					fmt.Println("options: abcdefghijklmnopqrstuvwxyz")
					return
				} else if os.Args[i][0] == '-' && os.Args[i][1] == 'h' {
					fmt.Println("options: abcdefghijklmnopqrstuvwxyz")
					return
				} else if v == '-' && l == 0 {
					continue
				}
				if Exist(v) != 0 {
					out[Exist(v)] = 1
				} else if Exist(v) == 0 {
					//		fmt.Println(string(v))
					fmt.Println("Invalid Option")
					return
				}
				// fmt.Println(v)
			}
		}
		for i := 0; i < len(out); i++ {
			if (i+1)%8 == 0 && i != 0 {
				fmt.Print(out[i])
				fmt.Print(" ")
			} else {
				fmt.Print(out[i])
			}
		}

	}
}

func Exist(v rune) int {
	com := []string{"*", "*", "*", "*", "*", "*", "z", "y", "x", "w", "v", "u", "t", "s", "r", "q", "p", "o", "n", "m", "l", "k", "j", "i", "h", "g", "f", "e", "d", "c", "b", "a"}
	for i := 5; i < len(com); i++ {
		if string(v) == com[i] {
			return i
		}
	}
	return 0
}
 */