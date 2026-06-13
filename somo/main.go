package main

import (
	"fmt"
	"os"
)

// solutions counts how many valid solutions are found during backtracking.
var solutions int

// finalGrid stores the single valid solution (only one solution is allowed).
var finalGrid [9][9]int

// somo is a Sudoku solver that reads a 9x9 grid from command-line arguments,
// validates it, solves it using backtracking, and prints the unique solution.
func main() {
	if len(os.Args) != 10 {
		fmt.Println("Error")
		return
	}

	var grid [9][9]int

	for i := 0; i < 9; i++ {
		row := os.Args[i+1]

		if len(row) != 9 {
			fmt.Println("Error")
			return
		}

		for j := 0; j < 9; j++ {
			c := row[j]

			if c == '.' {
				grid[i][j] = 0
			} else if c >= '1' && c <= '9' {
				grid[i][j] = int(c - '0')
			} else {
				fmt.Println("Error")
				return
			}
		}
	}

	if !isGridValid(grid) {
		fmt.Println("Error")
		return
	}

	solve(&grid)

	if solutions != 1 {
		fmt.Println("Error")
		return
	}

	printGrid(finalGrid)
}

// isValid checks if a number can be placed at the given position.
// It verifies the row, column, and 3x3 box constraints.
func isValid(grid [9][9]int, row, col, num int) bool {
	for i := 0; i < 9; i++ {
		if grid[row][i] == num {
			return false
		}
		if grid[i][col] == num {
			return false
		}
	}

	startRow := (row / 3) * 3
	startCol := (col / 3) * 3

	for i := startRow; i < startRow+3; i++ {
		for j := startCol; j < startCol+3; j++ {
			if grid[i][j] == num {
				return false
			}
		}
	}

	return true
}

// isGridValid validates the initial grid by temporarily removing each number
// and checking if it can be placed again at the same position.
func isGridValid(grid [9][9]int) bool {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			if grid[i][j] != 0 {
				num := grid[i][j]
				grid[i][j] = 0

				if !isValid(grid, i, j, num) {
					return false
				}

				grid[i][j] = num
			}
		}
	}
	return true
}

// solve attempts to fill the grid using backtracking.
// It stops early if more than one solution is found.
func solve(grid *[9][9]int) {
	if solutions > 1 {
		return
	}

	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			if grid[row][col] == 0 {

				for num := 1; num <= 9; num++ {
					if isValid(*grid, row, col, num) {

						grid[row][col] = num
						solve(grid)
						grid[row][col] = 0
					}
				}

				return
			}
		}
	}

	solutions++
	finalGrid = *grid
}

// printGrid prints the solved Sudoku grid in the required format.
func printGrid(grid [9][9]int) {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			if j > 0 {
				fmt.Print(" ")
			}
			fmt.Print(grid[i][j])
		}
		fmt.Println()
	}
	fmt.Println()
}
