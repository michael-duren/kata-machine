# Tree DFS: bottom-up and top-down (`tree-dfs`)

## What it is for

Most binary tree problems are one recursive function. There are two shapes:
- **Bottom-up**: each call returns something about its subtree (height, best downward sum) to its parent, and the
  real answer, which may "bend" through a node, is tracked in an outer variable.
- **Top-down**: each call receives state from its parent (max so far on the path, depth, bounds) and passes updated
  state to its children.

## Spot it

- Bottom-up: "diameter", "balanced tree", "maximum path sum", "max depth", "subtree sums": the answer at a node
  combines answers from both children.
- Top-down: "good nodes" (compare with the path above), "path sum from root", "max depth by passing depth down",
  "validate BST with bounds".
- Rule of thumb: if the node needs info from **below**, return it; if it needs info from **above**, pass it.

## The idea

**Diameter** (longest path between any two nodes, counted in edges): the longest path that bends at node `n` is
`height(left) + height(right)`, where height is the number of nodes on the longest downward path. So `dfs(n)` returns
`1 + max(left, right)` (its height) to the parent, and along the way updates `best = max(best, left + right)`. The
value returned and the value recorded are different things; that is the core of this pattern.

**Max path sum**: same shape, with sums. `dfs(n)` returns the best sum of a path that starts at `n` and goes down one
side: `n.Val + max(left, right)`. Children with negative gains are worth skipping, so clamp each child's gain at 0.
The best path bending at `n` is `n.Val + left + right`; record it.

**Good nodes** (top-down): a node is good if its value is `>=` every value on the path from the root. Pass `best`
(the max seen above). At node `n`: if `n.Val >= best`, count it and use `n.Val` as the new best for its children.

## Steps

Diameter: `best := 0`; `var dfs func(*TreeNode) int`; `dfs(nil) = 0`; `l, r := dfs(n.Left), dfs(n.Right)`;
`best = max(best, l+r)`; return `1 + max(l, r)`. Call `dfs(root)`, return `best`.

MaxPathSum: `best := math.MinInt`; `dfs(nil) = 0`; `l := max(0, dfs(n.Left))`, `r := max(0, dfs(n.Right))`;
`best = max(best, n.Val+l+r)`; return `n.Val + max(l, r)`.

GoodNodes: `dfs(n, best) int`: nil gives 0; `good := 0`; if `n.Val >= best` { `good = 1`; `best = n.Val` }; return
`good + dfs(n.Left, best) + dfs(n.Right, best)`. Start with `dfs(root, root.Val)` (or 0 for an empty tree).

## Example

Tree `1(2(4,5),3)`: heights 4:1, 5:1, 2:2, 3:1. At node 1: left 2 + right 1 = 3 edges (4-2-1-3). Diameter 3.
Path sum on `-10(9, 20(15, 7))`: at 20: 20+15+7 = 42 is recorded; the root's best bend is smaller. Answer 42.
Good nodes in `3(1(3), 4(1, 5))`: 3, 3, 4 and 5 are good, so 4.

## Complexity

O(n) time (each node visited once), O(h) recursion depth, where h is the tree height.

## Pitfalls

- Returning the bent path (`l + r`) to the parent: a parent can only extend a path that goes down one side.
- Max path sum: initializing `best` to 0 fails for all-negative trees (the path must be non-empty).
- Diameter counts **edges**: `l + r` with heights measured in nodes gives exactly that.
- Good nodes: `>=`, not `>`.

## In this drill

- `TreeNode`: provided node type with `Val`, `Left`, `Right`.
- `Diameter(root)`: the number of edges on the longest path between any two nodes.
- `MaxPathSum(root)`: the largest sum of any non-empty path (any start and end node, no node used twice).
- `GoodNodes(root)`: how many nodes are `>=` every value on the path from the root down to them.
