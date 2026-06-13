package main

import (
	"fmt"
	"os"
)

// comcheck checks command-line arguments for specific keywords ("01", "galaxy", "galaxy 01")
// and prints an alert if any match is found.
func main() {
	for i := 1; i < len(os.Args); i++ {
		if os.Args[i] == "01" || os.Args[i] == "galaxy" || os.Args[i] == "galaxy 01" {
			fmt.Println("Alert!!!")
			break
		}
	}
}
