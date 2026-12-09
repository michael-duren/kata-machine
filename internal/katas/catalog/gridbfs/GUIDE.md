# Grid BFS with a directions array (`grid-bfs`)

## What it is for

Shortest number of moves through a grid (or any board) where every move costs 1. It is graph BFS where the nodes are
cells `(r, c)` and the edges are the legal moves, generated with a small `dirs` array instead of an adjacency list.

## Spot it

- "Fewest steps from start to target in a grid / maze", "shortest path in a binary matrix".
- Moves are uniform cost: 4 directions, 8 directions, or chess-piece jumps.
- Some cells are blocked (walls, obstacles).

Several starting cells at once (rotting oranges, distance to nearest gate) is `multi-source-bfs`; regions without
distances is `grid-dfs`.

## The idea

Run BFS from the start cell. A `dirs` array lists the moves as row/column offsets:
`{{1,0},{-1,0},{0,1},{0,-1}}` for 4-way, or the 8 knight jumps `{1,2},{2,1},...`. For each popped cell, try every
offset; skip moves that leave the grid, hit a wall, or reach a cell already seen. Record each new cell's distance as
its parent's distance + 1. The first time you reach the target, that distance is the answer.

A `dist` grid filled with -1 works as both the visited set and the answer store.

**Knight moves on an infinite board** has no grid to bound the search, so you add bounds yourself. The board is
symmetric, so solve for `(|x|, |y|)` instead of `(x, y)`. Then restrict the search to a small box around the
rectangle from the origin to the target (a margin of 2 is enough, since the shortest path never needs to wander
further). Use a map keyed by the cell (or an offset grid) for visited cells.

## Steps

1. If the start or target is blocked, return -1.
2. `dist[0][0] = 0`, `queue := [][2]int{{0, 0}}`.
3. Pop `cur`. For each `d` in `dirs`: `r, c := cur[0]+d[0], cur[1]+d[1]`. Skip if out of bounds, a wall, or
   `dist[r][c] >= 0`. Otherwise `dist[r][c] = dist[cur[0]][cur[1]] + 1` and push.
4. Return `dist[target]` (still -1 if unreachable).

## Example

```
0 0 0
1 1 0
0 0 0
```
From (0,0): (0,1)=1, (0,2)=2, (1,2)=3, (2,2)=4. The wall forces the detour. Answer 4 steps.
Knight to (2,1): one jump. Knight to (5,5): 4 jumps.

## Complexity

O(rows × cols) time and space for a grid (each cell enters the queue once, with 4 or 8 checks). Knight moves:
O(|x| × |y|) cells in the bounded box.

## Pitfalls

- Counting cells instead of steps (or vice versa): here the answer is the number of **moves**, so a 1×1 open grid is
  0. Some LeetCode versions count cells (path length) instead; read the statement.
- Not checking that the start/target cell is open.
- Mixing up rows and columns in the bounds check (`r < rows`, `c < cols`).
- Knight moves without bounding the search loops forever on an infinite board; without the abs-value symmetry,
  negative targets need a bigger box.

## In this drill

- `ShortestPath(grid)`: fewest 4-directional steps from the top-left to the bottom-right through 0 cells (1 is a wall),
  or -1.
- `KnightMoves(x, y)`: fewest knight jumps from `(0,0)` to `(x,y)` on an infinite chessboard.
