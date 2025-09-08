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
