# Tree BFS, level by level (`tree-bfs`)

## What it is for

Visiting a tree one depth at a time: everything at depth 0, then depth 1, and so on. Use it whenever the answer is
organized by levels (per-level lists, the first/last node of each level, level sums, minimum depth).

## Spot it

- "Level order traversal", "zigzag level order", "average/sum/max of each level".
- "Right side view" (last node of each level), "left side view" (first node).
- "Minimum depth", "connect next pointers on the same level".

## The idea

Use a queue of nodes, starting with the root. The trick for separating levels: at the start of each round, the queue
holds **exactly** the nodes of one level. Record `size := len(queue)`, then pop exactly `size` nodes, collecting their
values and enqueuing their children. Children enqueued during this round belong to the next level, and the size
snapshot keeps you from processing them early.

Variations only change what you do with each level's values:
- right side view: keep the last value of each level;
- zigzag: reverse every other level's list (levels 1, 3, 5, ... counting from 0).

## Steps

1. If `root == nil`, return nil/empty.
2. `queue := []*TreeNode{root}`.
3. While the queue is non-empty: `size := len(queue)`; `level := []int{}`; repeat `size` times: pop the front, append
   its value, push its non-nil left then right children. Append `level` to the result.
4. Right side view: append `level[len(level)-1]`. Zigzag: reverse `level` when the level index is odd.

## Example

Tree `3(9, 20(15, 7))`: queue [3] gives [3]; then [9, 20] gives [9 20]; then [15, 7] gives [15 7].
Level order `[[3] [9 20] [15 7]]`, right view `[3 20 7]`, zigzag `[[3] [20 9] [15 7]]`.

## Complexity

O(n) time, O(w) space for the queue, where w is the widest level (up to n/2).

## Pitfalls

- Using `len(queue)` in the loop condition instead of a snapshot: you will mix levels.
- Pushing nil children.
- Zigzag: reversing the wrong levels (the second level is the first one reversed).
- Returning nil vs an empty slice for an empty tree; the tests accept an empty result.

## In this drill

- `TreeNode`: provided node type.
- `LevelOrder(root)`: node values level by level, left to right.
- `RightSideView(root)`: the last value of each level, from top to bottom.
- `ZigzagLevelOrder(root)`: `LevelOrder` with every other level (the second, fourth, ...) reversed.
