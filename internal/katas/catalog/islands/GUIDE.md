# Grid flood fill (`grid-dfs`)

## What it is for

Treating a 2D grid as a graph where each cell connects to its 4 neighbors (up, down, left, right), and finding or
measuring **connected regions** of matching cells. "Flood fill" is the paint-bucket tool: start in one cell and spread
to every connected cell of the same kind.

## Spot it

- A grid of `'1'/'0'`, land/water, colors, `'O'/'X'`, and a question about groups/regions/islands.
- "Number of islands", "max area of island", "surrounded regions", "which cells can reach both oceans".
- You need to visit every cell of a connected region once, and distances do not matter (if they do, use grid BFS).

## The idea

Scan every cell. When you hit a cell that starts a new region (land you have not visited), count it and flood fill
from it so every cell of that region is marked visited. Later cells of that region are skipped, so each region is
counted exactly once.

The flood fill itself is DFS on the implicit grid graph: from `(r, c)`, recurse into `(r+1,c)`, `(r-1,c)`, `(r,c+1)`,
`(r,c-1)`. Put all the "should I stop?" checks at the top of the function: out of bounds, not land, already visited.

The cheapest visited marker is to overwrite the cell (`'1'` becomes `'0'`, "sinking" the island). The problems here
allow modifying the grid; otherwise use a separate `visited [][]bool`.

For **area**, make the DFS return the number of cells it sank: `1 + dfs(down) + dfs(up) + dfs(right) + dfs(left)`,
and 0 for a cell that stops immediately.

## Steps

1. `dfs(r, c)`: if `r` or `c` is out of range, or `grid[r][c]` is not land, return (0).
2. Mark the cell: `grid[r][c] = '0'` (or 0).
3. Recurse in the 4 directions (sum the results for area, plus 1 for this cell).
4. Main loop: for every `r`, `c`: if `grid[r][c]` is land, `count++` (or `best = max(best, dfs(r, c))`) and `dfs(r, c)`.

## Example

```
1 1 0
0 1 0
0 0 1
```
(0,0) is land: count 1, flood sinks (0,0), (0,1), (1,1). Scanning continues; those are water now. (2,2) is land:
count 2, sinks it. Answer 2 islands; the largest area is 3.

## Complexity

O(rows × cols) time: each cell is sunk at most once and checked a constant number of times. Recursion depth can reach
O(rows × cols) for one huge island.

## Pitfalls

- Marking the cell **after** recursing instead of before: neighbors recurse back into it forever.
- Bounds checks in the wrong order: check `r >= 0 && r < rows` before indexing `grid[r]`.
- Diagonal cells are not connected in these problems; only 4 directions.
- `NumIslands` uses bytes (`'1'`), `MaxAreaOfIsland` uses ints (`1`): compare against the right type.

## In this drill

- `NumIslands(grid)`: number of groups of 4-directionally connected `'1'` cells in a byte grid; you may modify it.
- `MaxAreaOfIsland(grid)`: size of the largest island of `1` cells in an int grid, or 0 if there is none.
