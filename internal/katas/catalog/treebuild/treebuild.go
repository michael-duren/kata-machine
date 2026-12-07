// Package treebuild is the tree construction from traversals kata.
package treebuild

// TreeNode is a binary tree node.
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// BuildTree rebuilds a tree with distinct values from its preorder and inorder traversals.
// Template: preorder[0] is the root; its inorder index splits left/right; map value to inorder index for O(n).
func BuildTree(preorder, inorder []int) *TreeNode {
	index := make(map[int]int, len(inorder))
	for i, v := range inorder {
		index[v] = i
	}
	next := 0
	var build func(lo, hi int) *TreeNode
	build = func(lo, hi int) *TreeNode {
		if lo > hi {
			return nil
		}
		v := preorder[next]
		next++
		mid := index[v]
		n := &TreeNode{Val: v}
		n.Left = build(lo, mid-1)
		n.Right = build(mid+1, hi)
		return n
	}
	return build(0, len(inorder)-1)
}

// SortedArrayToBST builds a height-balanced BST from ascending values, choosing the middle (lower) element as root.
func SortedArrayToBST(nums []int) *TreeNode {
	if len(nums) == 0 {
		return nil
	}
	mid := (len(nums) - 1) / 2
	return &TreeNode{Val: nums[mid], Left: SortedArrayToBST(nums[:mid]), Right: SortedArrayToBST(nums[mid+1:])}
}
