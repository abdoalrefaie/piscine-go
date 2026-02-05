package main

import (
	"fmt"
	"os"
)

/*
We need to:
1) Read the sudoku from command-line arguments
2) Validate the input
3) Solve the sudoku using backtracking
4) Make sure there is ONLY ONE solution
5) Print the solution or "Error"
*/

// Count how many solutions we find
var solutions int

// Store the valid solution (only one allowed)
var finalGrid [9][9]int

func main() {

	// ------------------------------------------------
	// STEP 1: Check number of arguments
	// We expect exactly 9 rows (arguments)
	// ------------------------------------------------
	if len(os.Args) != 10 {
		fmt.Println("Error")
		return
	}

	var grid [9][9]int

	// ------------------------------------------------
	// STEP 2: Parse input and build the grid
	// '.'  -> empty cell (0)
	// '1-9' -> numbers
	// Anything else -> Error
	// ------------------------------------------------
	for i := 0; i < 9; i++ {
		row := os.Args[i+1]

		// Each row must have exactly 9 characters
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

	// ------------------------------------------------
	// STEP 3: Validate the initial grid
	// Check if the given numbers already break sudoku rules
	// ------------------------------------------------
	if !isGridValid(grid) {
		fmt.Println("Error")
		return
	}

	// ------------------------------------------------
	// STEP 4: Solve the sudoku using backtracking
	// ------------------------------------------------
	solve(&grid)

	// ------------------------------------------------
	// STEP 5: Check number of solutions
	// Valid sudoku must have EXACTLY one solution
	// ------------------------------------------------
	if solutions != 1 {
		fmt.Println("Error")
		return
	}

	// ------------------------------------------------
	// STEP 6: Print the final solved grid
	// ------------------------------------------------
	printGrid(finalGrid)
}

// ==================================================
// RULES SECTION
// ==================================================

/*
isValid checks if a number can be placed in a cell:
- Not in the same row
- Not in the same column
- Not in the same 3x3 box
*/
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

/*
isGridValid checks the initial grid for conflicts.
We temporarily remove a number and check if it can be placed again.
*/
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

// ==================================================
// SOLVER SECTION (BACKTRACKING)
// ==================================================

/*
solve tries to fill the sudoku grid using backtracking.

Algorithm:
1) Find an empty cell (0)
2) Try numbers from 1 to 9
3) If a number is valid, place it and continue recursively
4) If no number works, backtrack (remove number)
5) Count how many solutions we find
*/
func solve(grid *[9][9]int) {

	// If we already found more than one solution, stop
	if solutions > 1 {
		return
	}

	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {

			// Find first empty cell
			if grid[row][col] == 0 {

				// Try numbers 1 to 9
				for num := 1; num <= 9; num++ {

					// Check if number is allowed
					if isValid(*grid, row, col, num) {

						// Place number
						grid[row][col] = num

						// Continue solving
						solve(grid)

						// Backtrack (remove number)
						grid[row][col] = 0
					}
				}

				// Important:
				// If no number fits here, stop and backtrack
				return
			}
		}
	}

	// If no empty cells left, we found a solution
	solutions++
	finalGrid = *grid
}

// ==================================================
// OUTPUT SECTION
// ==================================================

/*
printGrid prints the solved sudoku in the required format
*/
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