// Package treedepth is the bottom-up (postorder) tree recursion kata.
package treedepth

// TreeNode is a binary tree node.
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// MaxDepth returns the number of nodes on the longest root-to-leaf path; 0 for nil.
// Template: answer(n) = combine(answer(n.Left), answer(n.Right)) with a nil base case.
func MaxDepth(root *TreeNode) int {
	if root == nil {
		return 0
	}
	return 1 + max(MaxDepth(root.Left), MaxDepth(root.Right))
}

// MinDepth returns the number of nodes on the shortest root-to-leaf path; 0 for nil.
func MinDepth(root *TreeNode) int {
	switch {
	case root == nil:
		return 0
	case root.Left == nil:
		return 1 + MinDepth(root.Right)
	case root.Right == nil:
		return 1 + MinDepth(root.Left)
	}
	return 1 + min(MinDepth(root.Left), MinDepth(root.Right))
}

// IsBalanced reports whether every node's subtree heights differ by at most one; return -1 upward to short-circuit.
func IsBalanced(root *TreeNode) bool {
	var height func(*TreeNode) int
	height = func(n *TreeNode) int {
		if n == nil {
			return 0
		}
		l, r := height(n.Left), height(n.Right)
		if l < 0 || r < 0 || l-r > 1 || r-l > 1 {
			return -1
		}
		return 1 + max(l, r)
	}
	return height(root) >= 0
}

// IsSymmetric reports whether the tree is a mirror of itself.
func IsSymmetric(root *TreeNode) bool {
	var mirror func(a, b *TreeNode) bool
	mirror = func(a, b *TreeNode) bool {
		if a == nil || b == nil {
			return a == b
		}
		return a.Val == b.Val && mirror(a.Left, b.Right) && mirror(a.Right, b.Left)
	}
	return root == nil || mirror(root.Left, root.Right)
}
