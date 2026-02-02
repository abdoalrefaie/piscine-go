package main

import (
	"fmt"
	"os"
)

func main() {
	file, err := os.Open(os.Args[1])

	if err != nil || len(os.Args) == 1 {
		fmt.Println("File name missing")
		return
	}
	if len(os.Args) != 2 && len(os.Args) != 1 {
		fmt.Println("Too many arguments")
		return
	}
	arr := make([]byte, 34)
	n, _ := file.Read(arr)
	fmt.Print(string(arr[:n]))
	defer file.Close()
}
