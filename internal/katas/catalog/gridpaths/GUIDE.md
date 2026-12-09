# Grid DP with one rolling row (`dp-grid`)

## What it is for

Counting or optimizing paths through a grid when you can only move **right or down** (so there are no cycles). Each
cell's answer depends only on the cell above and the cell to its left, so you fill the grid row by row, and a single
row of storage is enough.

## Spot it

- "Unique paths", "unique paths with obstacles", "minimum path sum".
- "Maximal square" (the cell depends on up, left and up-left).
- Moves only go right/down (or another direction where you can order the cells so that dependencies are always
  filled first).

## The idea

Unique paths: the number of ways to reach `(r, c)` = ways to reach the cell above + ways to reach the cell to the
left. The first row and first column have exactly 1 way each.

With one row `dp` of length `cols`: before processing row r, `dp[c]` holds row r-1's value (the cell above). Update
left to right: `dp[c] += dp[c-1]`, where `dp[c-1]` was already updated for row r (the cell to the left). One array
holds "above" and "left" at the same time.

Obstacles: a blocked cell has 0 ways (`dp[c] = 0`); the start cell is 1 if open.

Min path sum: `dp[c] = grid[r][c] + min(above, left)`, where the first row can only come from the left and the first
column only from above.

Maximal square: `dp[r][c]` = the side of the largest all-'1' square whose **bottom-right** corner is `(r, c)` =
`1 + min(up, left, up-left)` if the cell is '1', else 0. The answer is the largest side squared. With one row, keep
the up-left value in a variable before overwriting it.

## Steps

UniquePaths: `dp` all 1; for `r := 1..m-1`, `c := 1..n-1`: `dp[c] += dp[c-1]`; return `dp[n-1]`.

Obstacles: `dp[0] = 1` if the start is open; for each row, for each c: if blocked `dp[c] = 0`, else if `c > 0`
`dp[c] += dp[c-1]`.

MinPathSum: fill row 0 as a running sum; for later rows: `dp[0] += grid[r][0]`, then
`dp[c] = grid[r][c] + min(dp[c], dp[c-1])`.

MaximalSquare: track `best` side; return `best * best`.

## Example

UniquePaths(3, 7) = 28. MinPathSum of `[[1,3,1],[1,5,1],[4,2,1]]` = 7 (1→3→1→1→1).
MaximalSquare with a 2×2 block of '1's somewhere returns 4.

## Complexity

O(rows × cols) time, O(cols) space.

## Pitfalls

- Obstacle in the first row/column: every cell after it in that row/column is unreachable; the rolling update handles
  it if you do not pre-fill the row with 1s.
- MaximalSquare returns the **area** (side squared), and the grid holds bytes `'1'`/`'0'`.
- Overwriting up-left before reading it in the one-row maximal square.

## In this drill

- `UniquePaths(m, n)`: the number of right/down paths from the top-left to the bottom-right of an m × n grid.
- `MinPathSum(grid)`: the smallest sum of cell values along a right/down path from top-left to bottom-right.
- `UniquePathsWithObstacles(grid)`: `UniquePaths` where cells equal to 1 are blocked.
- `MaximalSquare(matrix)`: the area of the largest square containing only `'1'` cells.
