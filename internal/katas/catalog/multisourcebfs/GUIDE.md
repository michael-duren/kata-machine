# Multi-source BFS (`multi-source-bfs`)

## What it is for

Distances (or spreading time) from the **nearest** of many starting points at once. Instead of running BFS from each
source separately, you put all sources in the queue at distance 0 and run BFS once. Each cell is then reached first
from whichever source is closest.

## Spot it

- Something spreads from several places simultaneously, one step per minute (Rotting Oranges, fire, infection).
- "Distance from each cell to the nearest X" (01 Matrix, Walls and Gates).
- Running single-source BFS from every source would be too slow (O(sources × cells)).

## The idea

Picture all sources as connected to one invisible super-source with an edge of length 0. BFS from that super-source
is the same as starting with every real source already in the queue. Because BFS processes in distance order, the
first time any cell is reached, it is from its nearest source.

For "how many minutes until everything is infected", process the queue **level by level**: each level is one minute.
Count the fresh cells up front, decrement as they rot, and at the end check whether any are left (some were
unreachable, answer -1).

For distance maps, initialize a `dist` grid to -1, set every source to 0 and enqueue it, then BFS: each neighbor with
`dist == -1` gets `dist = parent + 1`.

## Steps

Rotting Oranges:
1. Scan the grid: enqueue every rotten orange (2), count every fresh orange (1).
2. If `fresh == 0`, return 0.
3. `minutes := 0`. While the queue is non-empty and `fresh > 0`: process exactly `len(queue)` cells; for each, rot its
   fresh 4-neighbors (set to 2, `fresh--`, enqueue). After the level, `minutes++`.
4. Return `minutes` if `fresh == 0`, else -1.

Nearest zero: `dist` all -1; enqueue every 0 cell with distance 0; BFS assigning `dist[n] = dist[cur] + 1` to
unvisited neighbors.

## Example

```
2 1 1
1 1 0
0 1 1
```
Minute 1: (0,1), (1,0) rot. Minute 2: (0,2), (1,1). Minute 3: (2,1). Minute 4: (2,2). Answer 4.
`{{2,1,1},{0,1,1},{1,0,1}}`: the orange at (2,0) is walled off by empty cells, so the answer is -1.

## Complexity

O(rows × cols) time and space: each cell is enqueued at most once.

## Pitfalls

- Running BFS from one source at a time: correct but too slow, and the minute counting breaks.
- Counting a minute even when the last level rotted nothing (stop the loop when `fresh == 0`).
- Grid with no fresh oranges at all: the answer is 0, even with no rotten ones.
- Grid with fresh oranges but no rotten ones: -1.

## In this drill

- `OrangesRotting(grid)`: minutes until no fresh orange (1) remains while rot (2) spreads to 4-neighbors each minute;
  -1 if some fresh orange can never rot. Empty cells are 0.
- `NearestZero(mat)`: for every cell of a 0/1 matrix, the distance (in 4-directional steps) to the nearest 0.
