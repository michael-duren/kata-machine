// Package treediameter is the tree DFS template: bottom-up (return a value, track a global) and top-down (pass state).
package treediameter

// TreeNode is a binary tree node.
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// Diameter returns the number of edges on the longest path between any two nodes.
// Template: dfs returns the height to the parent and updates best with the path bending at this node.
func Diameter(root *TreeNode) int {
	best := 0
	var height func(*TreeNode) int
	height = func(n *TreeNode) int {
		if n == nil {
			return 0
		}
		l, r := height(n.Left), height(n.Right)
		best = max(best, l+r)
		return 1 + max(l, r)
	}
	height(root)
	return best
}

// MaxPathSum returns the largest sum of any non-empty path; dfs returns the best downward gain, clamped at 0.
func MaxPathSum(root *TreeNode) int {
	best := root.Val
	var gain func(*TreeNode) int
	gain = func(n *TreeNode) int {
		if n == nil {
			return 0
		}
		l, r := max(gain(n.Left), 0), max(gain(n.Right), 0)
		best = max(best, n.Val+l+r)
		return n.Val + max(l, r)
	}
	gain(root)
	return best
}

// GoodNodes counts nodes whose value is >= every value on the path from the root to them.
// Template (top-down): dfs(n, state) passes path state (here the max so far) down to the children.
func GoodNodes(root *TreeNode) int {
	var dfs func(n *TreeNode, best int) int
	dfs = func(n *TreeNode, best int) int {
		if n == nil {
			return 0
		}
		good := 0
		if n.Val >= best {
			good, best = 1, n.Val
		}
		return good + dfs(n.Left, best) + dfs(n.Right, best)
	}
	if root == nil {
		return 0
	}
	return dfs(root, root.Val)
}
