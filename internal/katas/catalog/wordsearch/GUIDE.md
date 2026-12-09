# Grid backtracking (`grid-backtrack`)

## What it is for

Searching for a path through grid cells where each cell can be used **at most once per path**, such as tracing a word
through adjacent letters. It combines grid DFS (4 directions, bounds checks) with backtracking: mark a cell while it
is on the current path, and unmark it when you return so other paths can use it.

## Spot it

- "Word search": can the word be traced through adjacent cells without reusing a cell?
- "Word Search II": many words at once (same DFS, driven by a trie).
- Paths in a grid where revisiting within one path is not allowed, but different paths may share cells.

Flood fill (`grid-dfs`) never unmarks, because there each cell only needs to be visited once overall; here a cell can
be on many different candidate paths, one at a time.

## The idea

`dfs(r, c, i)` asks: "starting at cell (r, c), can I match `word[i:]`?"
1. If `i == len(word)`, everything matched: true.
2. If (r, c) is out of bounds, or `board[r][c] != word[i]`, fail.
3. Mark the cell as used (overwrite it with a sentinel like `'#'`, saving the original letter).
4. Recurse into the 4 neighbors with `i+1`; if any succeeds, the answer is true.
5. Restore the cell's letter (the backtrack), then return the result.

Try `dfs(r, c, 0)` from every cell.

The sentinel trick works because `'#'` never equals a letter in the word, so step 2 rejects revisits for free.

## Steps

1. `rows, cols := len(board), len(board[0])`.
2. `dfs(r, c, i) bool`: `if i == len(word) { return true }`; bounds and letter check; `saved := board[r][c]`;
   `board[r][c] = '#'`; `found := dfs(r+1,c,i+1) || dfs(r-1,c,i+1) || dfs(r,c+1,i+1) || dfs(r,c-1,i+1)`;
   `board[r][c] = saved`; return `found`.
3. For every cell: if `dfs(r, c, 0)` return true. Return false.

## Example

```
A B C E
S F C S
A D E E
```
"ABCCED": A(0,0), B(0,1), C(0,2), C(1,2), E(2,2), D(2,1): true. "ABCB": the second B would need to reuse (0,1), which
is marked, so false. "SEE": S(1,3), E(2,3), E(2,2): true.

## Complexity

O(rows × cols × 3^L) for a word of length L (each step has at most 3 new directions). O(L) recursion depth.

## Pitfalls

- Forgetting to restore the cell: later searches see a corrupted board.
- Put the `i == len(word)` success check **before** the bounds check. Otherwise, when the last letter sits on the
  edge, the call after it steps out of bounds and reports failure even though the word was fully matched.
- Marking with a value that could match a letter.
- Returning early without restoring (use the `found := ...` then restore pattern).

## In this drill

- `Exist(board, word)`: whether `word` can be traced through 4-directionally adjacent cells of the byte grid without
  using any cell twice.
