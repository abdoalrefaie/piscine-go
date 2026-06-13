# Piscine Go — 01 Edu

A comprehensive collection of Go programming exercises completed as part of the **01 Edu Piscine** program. This repository demonstrates foundational and intermediate Go skills, including algorithms, data structures, recursion, string manipulation, pointer arithmetic, and problem-solving.

---

## Learning Objectives

- Master Go syntax, control flow, and idiomatic Go style
- Develop strong algorithmic thinking and problem-solving skills
- Understand pointers, memory management, and data structures (linked lists, binary trees)
- Practice recursion, iteration, and working with slices/maps
- Write clean, documented, and maintainable Go code
- Parse command-line arguments and build CLI tools
- Implement backtracking algorithms (Sudoku solver)

---

## Features

- ✅ **60+ standalone exercises** covering core Go topics
- ✅ **Clean GoDoc-style comments** on all functions
- ✅ **Consistent code formatting** and idiomatic naming
- ✅ **Sudoku solvers** using backtracking with validation
- ✅ **Linked list and binary tree** implementations
- ✅ **Shell scripting** exercises for Unix familiarity

---

## Repository Structure

```
piscine-go/
├── *.go                   # Root-level package piscine functions
├── go.mod / go.sum        # Go module definition
│
├── boolean/               # CLI argument parity checker
├── comcheck/              # Keyword alert system
├── displayfile/           # File reading exercise
├── fixthemain/            # Door state machine (debugging)
├── interface/             # Interface and polymorphism demo
├── pilot/                 # Struct and constant exercise
├── point/                 # Pointer and struct exercise
├── pointerstotest/        # Multi-level pointer manipulation
├── printalphabet/         # Print a-z
├── printdigits/           # Print 0-9
├── printreversealphabet/  # Print z-a
├── somo/                  # Sudoku solver (v1)
├── Sudoku/                # Sudoku board analyzer
├── Sudoku2/               # Sudoku solver (v2, cleaned)
├── test/                  # Unix-style options parser (bitwise)
├── testfile/              # Log file analyzer
│
├── hello.sh               # Bash hello
├── myfamily.sh            # Superhero API query
├── to-git-or-not-to-git.sh
├── who-are-you.sh
├── look                   # find command exercise
├── mastertheLS            # ls formatting exercise
└── r                      # Single letter output
```

---

## Exercise Catalog

### String Manipulation

| Exercise | Description |
|----------|-------------|
| `AlphaCount` | Count alphabetic characters in a string |
| `Capitalize` | Capitalize first letter of each word |
| `Compare` | Lexicographic string comparison |
| `Concat` | Concatenate two strings |
| `ConcatParams` | Join strings with newlines |
| `FirstRune` | Extract first rune of a string |
| `Index` | Find substring position |
| `IsAlpha` | Check if string is alphanumeric |
| `IsLower` | Check if string is lowercase |
| `IsNumeric` | Check if string contains only digits |
| `IsPrintable` | Check if string is printable ASCII |
| `IsUpper` | Check if string is uppercase |
| `Join` | Join strings with a separator |
| `JumpOver` | Extract every 3rd character |
| `LastRune` | Extract last rune of a string |
| `NRune` | Extract nth rune of a string |
| `PrintStr` | Print string via z01.PrintRune |
| `Rot14` | ROT14 cipher (shift by 14) |
| `SplitWhiteSpaces` | Split string by whitespace |
| `StrLen` | Count runes in a string |
| `StrRev` | Reverse a string |
| `ToLower` | Convert to lowercase |
| `ToUpper` | Convert to uppercase |
| `TrimAtoi` | Extract and convert integer from string |

### Mathematics & Recursion

| Exercise | Description |
|----------|-------------|
| `ActiveBits` | Count active bits in binary representation |
| `CollatzCountdown` | Collatz conjecture step counter |
| `DivMod` | Integer division and remainder |
| `Fibonacci` | Recursive Fibonacci sequence |
| `FoodDeliveryTime` | Switch-based prep time lookup |
| `IsPrime` | Prime number detection |
| `IterativeFactorial` | Factorial via iteration |
| `IterativePower` | Exponentiation via iteration |
| `MakeRange` | Generate integer range slice |
| `Max` | Find maximum in a slice |
| `PrintComb` | Print all 3-digit ascending combinations |
| `PrintNbrInOrder` | Print digits of a number in ascending order |
| `RecursiveFactorial` | Factorial via recursion |
| `RecursivePower` | Exponentiation via recursion |
| `Sqrt` | Integer square root (perfect squares) |

### Slices & Arrays

| Exercise | Description |
|----------|-------------|
| `AppendRange` | Generate ascending range slice |
| `Compact` | Remove empty strings in-place |
| `CountIf` | Count elements satisfying a predicate |
| `DealAPackOfCards` | Deal 12 cards to 4 players |
| `DescendAppendRange` | Generate descending range slice |
| `DescendComb` | Print all descending 2-digit combos |
| `Enigma` | Multi-level pointer circular swap |
| `ForEach` | Apply function to each slice element |
| `IsSorted` | Check if slice is sorted |
| `LoafOfBread` | Text transformation with spacing rules |
| `Map` | Apply bool function to int slice |
| `PodiumPosition` | Sort podium entries by rank |
| `ReverseMenuIndex` | Reverse a slice |
| `RockAndRoll` | Divisibility classification |
| `ShoppingListSort` | Sort strings by length |
| `ShoppingSummaryCounter` | Word frequency counter |
| `StringToIntSlice` | Convert string to rune value slice |
| `Unmatch` | Find integer with odd occurrence count |
| `Any` | Check if any element satisfies predicate |

### Pointers

| Exercise | Description |
|----------|-------------|
| `DivMod` | Division via output pointers |
| `PointOne` | Set int to 1 via pointer |
| `Swap` | Swap two integers |
| `UltimateDivMod` | Division with pointer reuse |
| `UltimatePointOne` | Set value via triple pointer |

### Linked Lists

| Exercise | Description |
|----------|-------------|
| `ListPushBack` | Append node to end |
| `ListPushFront` | Prepend node to front |
| `ListSize` | Count nodes |
| `ListLast` | Get last node data |
| `ListClear` | Clear all nodes |
| `ListAt` | Get node at position |
| `ListReverse` | Reverse list by value swapping |
| `ListForEach` | Apply function to each node |
| `ListForEachIf` | Apply function conditionally |

### Binary Trees

| Exercise | Description |
|----------|-------------|
| `BTreeInsertData` | Insert into binary search tree |
| `BTreeApplyInorder` | In-order traversal |

### CLI & Main Packages

| Package | Description |
|---------|-------------|
| `boolean/` | Check if argument count is even/odd |
| `comcheck/` | Alert on specific keywords |
| `displayfile/` | Read and display a file |
| `fixthemain/` | Door state machine |
| `interface/` | Interface polymorphism (Person/Dog) |
| `pilot/` | Struct and constant usage |
| `point/` | Point struct with pointer setter |
| `pointerstotest/` | Triple-pointer manipulation |
| `printalphabet/` | Print lowercase alphabet |
| `printdigits/` | Print digits 0–9 |
| `printreversealphabet/` | Print alphabet in reverse |
| `somo/` | Sudoku solver with backtracking |
| `Sudoku/` | Sudoku board analyzer |
| `Sudoku2/` | Cleaned Sudoku solver |
| `test/` | Bitwise options parser |
| `testfile/` | Log file parser and report generator |

---

## Installation

### Prerequisites

- [Go](https://go.dev/dl/) 1.25 or later
- Git

### Clone & Run

```bash
git clone https://github.com/<your-username>/piscine-go.git
cd piscine-go

# Run a specific package (e.g., printalphabet)
go run ./printalphabet

# Run a Sudoku solver
go run ./Sudoku2 ".1..7.9.." "..3...2.." ".8..5...7" "7...9.1.." ".....4..." "..1.6...3" "5...3..8." "..6...4.." "..9.2..5."

# Use the options parser
go run ./test -abc -def

# Analyze a log file
go run ./testfile server.log report.txt
```

You can also build a standalone binary:

```bash
go build -o printalphabet ./printalphabet
./printalphabet
```

---

## Technologies Used

- **Go** — primary programming language
- **z01** — 01 Edu custom PrintRune library
- **Git** — version control
- **Bash** — shell scripting exercises

---

## Skills Demonstrated

| Skill | Examples |
|-------|----------|
| **Go fundamentals** | Variables, control flow, functions, packages |
| **String manipulation** | Rune/byte handling, case conversion, search |
| **Recursion** | Fibonacci, factorial, power, backtracking |
| **Data structures** | Linked lists, binary trees, slices, maps |
| **Pointers** | Single through triple pointer levels |
| **Algorithms** | Sorting (bubble), searching, backtracking |
| **Bitwise operations** | Active bits, options parser |
| **CLI tools** | Argument parsing, file I/O |
| **Code documentation** | GoDoc-style comments throughout |
| **Shell scripting** | curl, jq, find, ls pipelines |

---

## About the 01 Edu Piscine

The **Piscine** is an intensive, project-based coding bootcamp by **[01 Edu](https://01.edu/)** (formerly Zone01). Participants are immersed in a full-time, peer-learning environment where they solve progressively harder algorithmic challenges. The "Piscine" (French for "swimming pool") metaphor reflects the sink-or-swim immersion approach.

This repository contains my solutions to the Go track exercises, showcasing growth from basic syntax to complex backtracking algorithms.

---

## License

This project is for portfolio and educational purposes.
