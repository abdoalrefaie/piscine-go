package main

import (
	"fmt"
	"os"
)

// Count how many solutions we find
var solutions int

// Store the valid solution (only one allowed)
var finalGrid [9][9]int

func main() {

	// STEP 1: Check number of arguments (must be 9 rows)
	if len(os.Args) != 10 {
		fmt.Println("Error")
		return
	}

	var grid [9][9]int

	// STEP 2: Parse input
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

	// STEP 3: Validate initial grid
	if !isGridValid(grid) {
		fmt.Println("Error")
		return
	}

	// STEP 4: Solve using backtracking
	solve(&grid)

	// STEP 5: Must have exactly ONE solution
	if solutions != 1 {
		fmt.Println("Error")
		return
	}

	// STEP 6: Print solution
	printGrid(finalGrid)
}

// --------------------------------------------------
// Check if a number can be placed in a position
// --------------------------------------------------
func isValid(grid [9][9]int, row, col, num int) bool {

	// Check row and column
	for i := 0; i < 9; i++ {
		if grid[row][i] == num {
			return false
		}
		if grid[i][col] == num {
			return false
		}
	}

	// Check 3x3 box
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

// --------------------------------------------------
// Validate the initial grid (no conflicts)
// --------------------------------------------------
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

// --------------------------------------------------
// Solve sudoku using backtracking
// --------------------------------------------------
func solve(grid *[9][9]int) {

	// Stop if more than one solution is found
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

	// One complete solution found
	solutions++
	finalGrid = *grid
}

// --------------------------------------------------
// Print the grid in the required format
// --------------------------------------------------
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