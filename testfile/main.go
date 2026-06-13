package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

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
	out:= strings.Fields(content)
	// fmt.Println(out)
	m := make(map[string]int)
	
	for i:=0; i<len(out) ; i++{
		switch out[i] {
		case "[INFO]":
			m[out[i]]++
			// fmt.Println(m[""])
		case "[ERROR]":
			m[out[i]]++
		case "[WARNING]":
			m[out[i]]++
		}
	}
	// fmt.Println(m["[INFO]"])
	strout:=""
	maximum:=slices.Max([]int{m["[INFO]"],m["[ERRPR]"],m["[WARNING]"]})
	strout=strout+ "INFO: \n" + string(m["[INFO]"])
	strout=strout+ "INFO: \n" + string(m["[WARNING]"])
	strout=strout+ "INFO: \n" + string(m["[ERROR]"])
	strout=strout+ "Most common: \n" + string(maximum)
	erro:=writeFile("report.txt", content)
	if erro!=nil{
		fmt.Println("ERor")
	}
}


func readFile(filename string) (string, error) {
	
	data, err := os.ReadFile(filename)
	return string(data), err
}


func writeFile(filename, content string) error {
	return os.WriteFile(filename, []byte(content), 0644)
}

