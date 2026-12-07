// Package validbst is the top-down bounds tree recursion kata.
package validbst

// TreeNode is a binary tree node.
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// IsValidBST reports whether every node is strictly greater than its left subtree and less than its right subtree.
// Template: pass (lo, hi) bounds down; left child gets (lo, n.Val), right child gets (n.Val, hi).
func IsValidBST(root *TreeNode) bool {
	var ok func(n *TreeNode, lo, hi *int) bool
	ok = func(n *TreeNode, lo, hi *int) bool {
		if n == nil {
			return true
		}
		if (lo != nil && n.Val <= *lo) || (hi != nil && n.Val >= *hi) {
			return false
		}
		return ok(n.Left, lo, &n.Val) && ok(n.Right, &n.Val, hi)
	}
	return ok(root, nil, nil)
}

// KthSmallest returns the k-th smallest value (1-indexed) in a BST via an inorder walk that stops early.
func KthSmallest(root *TreeNode, k int) int {
	var stack []*TreeNode
	cur := root
	for {
		for cur != nil {
			stack = append(stack, cur)
			cur = cur.Left
		}
		cur = stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		k--
		if k == 0 {
			return cur.Val
		}
		cur = cur.Right
	}
}
