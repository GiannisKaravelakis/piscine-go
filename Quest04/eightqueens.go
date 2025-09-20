package piscine

import "github.com/01-edu/z01"

func EightQueens() {
	positions := make([]int, 8)
	var results [][]int

	solveQueens(0, positions, &results)

	for _, sol := range results {
		for _, col := range sol {
			for i := 0; i < len(sol); i++ {
				if i == col {
					z01.PrintRune(rune(col+1) + '0')
				}
			}
		}
		z01.PrintRune('\n')
	}
}

func solveQueens(row int, positions []int, results *[][]int) {
	if row == len(positions) {
		solution := make([]int, len(positions))
		copy(solution, positions)
		*results = append(*results, solution)
		return
	}

	for col := 0; col < len(positions); col++ {
		if isSafe(positions, row, col) {
			positions[row] = col
			solveQueens(row+1, positions, results)
		}
	}
}

func isSafe(positions []int, row, col int) bool {
	for i := 0; i < row; i++ {
		if positions[i] == col || positions[i]-i == col-row || positions[i]+i == col+row {
			return false
		}
	}
	return true
}

/*package piscine

import "github.com/01-edu/z01"

func EightQueens() {
n := 8
cols := make([]bool, n)
diag1 := make([]bool, 2n-1)
diag2 := make([]bool, 2n-1)
pos := make([]int, n)

var solve func(row int)
solve = func(row int) {
	// printt
	if row == n {
		for i := 0; i < n; i++ {
			z01.PrintRune(rune('0' + pos[i]))
		}
		z01.PrintRune('\n')
		return
	}

	for col := 0; col < n; col++ {
		// calculate diagonals
		d1 := row + col
		d2 := row - col + (n - 1)
		// if not queen and free d1 and free d2
		if !cols[col] && !diag1[d1] && !diag2[d2] {
			// queen is captured
			pos[row] = col + 1
			// the cells are now full
			cols[col] = true
			diag1[d1] = true
			diag2[d2] = true
			// next queen
			solve(row + 1)
			// if queen not found the cells are empty
			cols[col] = false
			diag1[d1] = false
			diag2[d2] = false
		}
	}
}

solve(0)

}*/
