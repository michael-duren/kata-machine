// Package treetraversal is the recursive DFS traversal kata.
package treetraversal

// TreeNode is a binary tree node.
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// Preorder returns node values in root, left, right order.
// Template: var out []int; var dfs func(*TreeNode); dfs = func(n) { if n == nil { return }; ...; }; dfs(root).
func Preorder(root *TreeNode) []int {
	out := []int{}
	var dfs func(*TreeNode)
	dfs = func(n *TreeNode) {
		if n == nil {
			return
		}
		out = append(out, n.Val)
		dfs(n.Left)
		dfs(n.Right)
	}
	dfs(root)
	return out
}

// Inorder returns node values in left, root, right order.
func Inorder(root *TreeNode) []int {
	out := []int{}
	var dfs func(*TreeNode)
	dfs = func(n *TreeNode) {
		if n == nil {
			return
		}
		dfs(n.Left)
		out = append(out, n.Val)
		dfs(n.Right)
	}
	dfs(root)
	return out
}

// Postorder returns node values in left, right, root order.
func Postorder(root *TreeNode) []int {
	out := []int{}
	var dfs func(*TreeNode)
	dfs = func(n *TreeNode) {
		if n == nil {
			return
		}
		dfs(n.Left)
		dfs(n.Right)
		out = append(out, n.Val)
	}
	dfs(root)
	return out
}
