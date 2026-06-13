package main

import (
	"fmt"
	"os"
)

// Sudoku is a partial Sudoku board analyzer that reads a 9x9 grid from
// command-line arguments, prints it, and finds rows/columns where '1' is missing
// and '3' is present. It also identifies which 3x3 boxes are missing a given digit.
func main() {
	m := os.Args[1:]
	array := [][]byte{}
	for i := 0; i < len(m); i++ {
		a := []byte(m[i])
		array = append(array, []byte{})
		for z := 0; z < len(a); z++ {
			array[i] = append(array[i], a[z])
		}
	}

	for i := range array {
		for j := range array[i] {
			fmt.Printf("%s ", string(array[i][j]))
		}
		fmt.Println()
	}

	rows := []int{}
	for i := 0; i < 9; i++ {
		for z := 0; z < 9; z++ {
			if array[i][z] == '3' {
				break
			} else if array[i][z] != '1' && z == 8 {
				rows = append(rows, i)
			}
		}
	}

	col := []int{}
	for i := 0; i < 9; i++ {
		for z := 0; z < 9; z++ {
			if array[z][i] == '1' {
				break
			} else if array[z][i] != '1' && z == 8 {
				col = append(col, i)
			}
		}
	}

	count := -1
	farray := [][]int{}
	farray = append(farray, []int{})
	for _, v := range rows {
		for _, l := range col {
			if array[v][l] == '.' {
				count++
				fmt.Println(v, l)
				farray[count] = append(farray[count], v, l)
				farray = append(farray, []int{})
			}
		}
	}
	fmt.Println(farray)
	for i := range farray {
		for j := range farray[i] {
			fmt.Printf("%d ", farray[i][j])
		}
		fmt.Println()
	}

	fmt.Println(possibleBoxes(array, '1'))
}

// possibleBoxes returns the indices of 3x3 boxes that do NOT contain the given byte.
func possibleBoxes(grid [][]byte, ch byte) []int {
	has := [9]bool{}

	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			if grid[r][c] == ch {
				box := (r/3)*3 + (c / 3)
				has[box] = true
			}
		}
	}

	res := []int{}
	for box := 0; box < 9; box++ {
		if !has[box] {
			res = append(res, box)
		}
	}

	return res
}
