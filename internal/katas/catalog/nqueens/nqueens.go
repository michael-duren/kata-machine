// Package nqueens is the constraint backtracking kata.
package nqueens

import "strings"

// TotalNQueens counts placements of n non-attacking queens on an n x n board.
// Template: place row by row; track used columns, diagonals (r-c+n) and anti-diagonals (r+c) in boolean sets.
func TotalNQueens(n int) int {
	cols := make([]bool, n)
	diag := make([]bool, 2*n)
	anti := make([]bool, 2*n)
	var place func(r int) int
	place = func(r int) int {
		if r == n {
			return 1
		}
		count := 0
		for c := range n {
			if cols[c] || diag[r-c+n] || anti[r+c] {
				continue
			}
			cols[c], diag[r-c+n], anti[r+c] = true, true, true
			count += place(r + 1)
			cols[c], diag[r-c+n], anti[r+c] = false, false, false
		}
		return count
	}
	return place(0)
}

// SolveNQueens returns every board as rows of "." and "Q", in any order.
func SolveNQueens(n int) [][]string {
	var out [][]string
	queens := make([]int, n)
	cols := make([]bool, n)
	diag := make([]bool, 2*n)
	anti := make([]bool, 2*n)
	var place func(r int)
	place = func(r int) {
		if r == n {
			board := make([]string, n)
			for i, c := range queens {
				board[i] = strings.Repeat(".", c) + "Q" + strings.Repeat(".", n-c-1)
			}
			out = append(out, board)
			return
		}
		for c := range n {
			if cols[c] || diag[r-c+n] || anti[r+c] {
				continue
			}
			queens[r] = c
			cols[c], diag[r-c+n], anti[r+c] = true, true, true
			place(r + 1)
			cols[c], diag[r-c+n], anti[r+c] = false, false, false
		}
	}
	place(0)
	return out
}
