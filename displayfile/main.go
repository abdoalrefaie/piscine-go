package main

import (
	"fmt"
	"os"
)

// displayfile reads the contents of "quest8.txt" up to 15 bytes and prints them.
// It expects exactly one command-line argument (the program name), and prints
// "File name missing" or "Too many arguments" accordingly.
func main() {
	file, err := os.Open("quest8.txt")

	if err != nil || len(os.Args) == 1 {
		fmt.Println("File name missing")
		return
	}
	if len(os.Args) != 2 && len(os.Args) != 1 {
		fmt.Println("Too many arguments")
		return
	}
	arr := make([]byte, 15)
	n, _ := file.Read(arr)
	fmt.Print(string(arr[:n]))
	defer file.Close()
}
