// Package prefixsum2d is the 1D and 2D prefix sum (range query) kata.
package prefixsum2d

// Prefix answers range-sum queries on a slice in O(1) after O(n) setup.
type Prefix struct {
	sums []int
}

// NewPrefix builds sums with a leading zero so that Sum(l, r) = sums[r+1] - sums[l].
func NewPrefix(nums []int) *Prefix {
	sums := make([]int, len(nums)+1)
	for i, v := range nums {
		sums[i+1] = sums[i] + v
	}
	return &Prefix{sums: sums}
}

// Sum returns nums[l] + ... + nums[r] inclusive.
func (p *Prefix) Sum(l, r int) int {
	return p.sums[r+1] - p.sums[l]
}

// Matrix answers rectangle-sum queries on a grid in O(1) after O(rows*cols) setup.
type Matrix struct {
	sums [][]int
}

// NewMatrix builds a (rows+1) x (cols+1) table: s[i+1][j+1] = g[i][j] + s[i][j+1] + s[i+1][j] - s[i][j].
func NewMatrix(grid [][]int) *Matrix {
	rows := len(grid)
	cols := 0
	if rows > 0 {
		cols = len(grid[0])
	}
	sums := make([][]int, rows+1)
	for i := range sums {
		sums[i] = make([]int, cols+1)
	}
	for i := range rows {
		for j := range cols {
			sums[i+1][j+1] = grid[i][j] + sums[i][j+1] + sums[i+1][j] - sums[i][j]
		}
	}
	return &Matrix{sums: sums}
}

// Sum returns the sum of the rectangle with corners (r1, c1) and (r2, c2) inclusive.
func (m *Matrix) Sum(r1, c1, r2, c2 int) int {
	s := m.sums
	return s[r2+1][c2+1] - s[r1][c2+1] - s[r2+1][c1] + s[r1][c1]
}
