package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

// testfile reads a log file containing [INFO], [ERROR], [WARNING] tags,
// counts their occurrences, and writes a report to "report.txt".
func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go-reloaded <input_file> <output_file>")
		return
	}

	content, err := readFile(os.Args[1])
	if err != nil {
		fmt.Println("Error: could not read input file —", err)
		os.Exit(1)
	}
	out := strings.Fields(content)
	m := make(map[string]int)

	for i := 0; i < len(out); i++ {
		switch out[i] {
		case "[INFO]":
			m[out[i]]++
		case "[ERROR]":
			m[out[i]]++
		case "[WARNING]":
			m[out[i]]++
		}
	}
	strout := ""
	maximum := slices.Max([]int{m["[INFO]"], m["[ERROR]"], m["[WARNING]"]})
	strout = strout + "INFO: \n" + string(m["[INFO]"])
	strout = strout + "INFO: \n" + string(m["[WARNING]"])
	strout = strout + "INFO: \n" + string(m["[ERROR]"])
	strout = strout + "Most common: \n" + string(maximum)
	erro := writeFile("report.txt", content)
	if erro != nil {
		fmt.Println("ERor")
	}
}

// readFile reads the contents of a file and returns them as a string.
func readFile(filename string) (string, error) {

	data, err := os.ReadFile(filename)
	return string(data), err
}

// writeFile writes a string to a file with 0644 permissions.
func writeFile(filename, content string) error {
	return os.WriteFile(filename, []byte(content), 0644)
}

