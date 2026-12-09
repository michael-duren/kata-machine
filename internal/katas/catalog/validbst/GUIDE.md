# BST bounds check and inorder walk (`bst`)

## What it is for

Using the binary search tree property: every value in a node's left subtree is smaller than the node, and every value
in its right subtree is larger. Two templates come out of it: validating that property with bounds passed down the
tree, and walking the tree **inorder** (left, node, right), which visits a BST's values in sorted order.

## Spot it

- "Validate binary search tree".
- "K-th smallest element in a BST" (stop the inorder walk at the k-th node).
- "Lowest common ancestor in a BST" (walk down: both smaller go left, both larger go right, else here).
- Any time a BST question really wants "the sorted order" of the values.

## The idea

**Validation**: checking only each node against its direct children is not enough (a grandchild can violate the rule:
`5(4, 6(3, 7))` has 3 in the right subtree of 5). Instead, every node has an allowed open range `(lo, hi)`. The root
allows anything. Going left, the node's value becomes the new upper bound; going right, it becomes the new lower
bound. A node outside its range means the tree is invalid. Use pointers or a flag for "no bound yet" (or the min/max
int values, being careful with nodes that hold those exact values).

**K-th smallest**: an inorder traversal visits values in increasing order. Count nodes as you visit them and stop
when the count reaches k. The iterative version with an explicit stack makes stopping early easy:
1. push the current node and all its left descendants;
2. pop one (the next smallest), count it, and if it is the k-th, return it;
3. move to its right child and repeat.

## Steps

IsValidBST: `valid(n, lo, hi *int) bool`: nil is valid; if `lo != nil && n.Val <= *lo` or `hi != nil && n.Val >= *hi`
return false; return `valid(n.Left, lo, &n.Val) && valid(n.Right, &n.Val, hi)`.

KthSmallest: `stack := []*TreeNode{}`, `cur := root`; loop: while `cur != nil` { push cur; `cur = cur.Left` }; pop
into `cur`; `k--`; if `k == 0` return `cur.Val`; `cur = cur.Right`.

## Example

`5(1, 4(3, 6))`: node 4 is in 5's right subtree with range (5, ∞), but 4 < 5, so the tree is invalid.
KthSmallest on `5(3(2(1), 4), 6)` with k = 3: the inorder order is 1, 2, 3, 4, 5, 6, so the answer is 3.

## Complexity

O(n) time for validation; O(h + k) for k-th smallest. O(h) space for recursion or the stack.

## Pitfalls

- Comparing only with direct children.
- Using `<=`/`>=` wrong: BST values here are strictly ordered, so equal values are invalid.
- Using `math.MinInt`/`math.MaxInt` as bounds and a node holding exactly that value.
- K-th is 1-indexed.

## In this drill

- `TreeNode`: provided node type.
- `IsValidBST(root)`: whether every node is strictly greater than everything in its left subtree and strictly less
  than everything in its right subtree.
- `KthSmallest(root, k)`: the k-th smallest value (1-indexed) in a BST, using an inorder walk that stops early.
