// Package bst is the binary search tree insert/search/delete kata.
package bst

// TreeNode is a binary tree node.
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// Insert adds val (if absent) and returns the root. Template: recurse left/right and reassign the child pointer.
func Insert(root *TreeNode, val int) *TreeNode {
	if root == nil {
		return &TreeNode{Val: val}
	}
	switch {
	case val < root.Val:
		root.Left = Insert(root.Left, val)
	case val > root.Val:
		root.Right = Insert(root.Right, val)
	}
	return root
}

// Search returns the node holding val, or nil.
func Search(root *TreeNode, val int) *TreeNode {
	for root != nil && root.Val != val {
		if val < root.Val {
			root = root.Left
		} else {
			root = root.Right
		}
	}
	return root
}

// Delete removes val if present and returns the root.
// Template: 0/1 child: return the other child; 2 children: copy the inorder successor's value, delete it on the right.
func Delete(root *TreeNode, val int) *TreeNode {
	if root == nil {
		return nil
	}
	switch {
	case val < root.Val:
		root.Left = Delete(root.Left, val)
	case val > root.Val:
		root.Right = Delete(root.Right, val)
	case root.Left == nil:
		return root.Right
	case root.Right == nil:
		return root.Left
	default:
		succ := root.Right
		for succ.Left != nil {
			succ = succ.Left
		}
		root.Val = succ.Val
		root.Right = Delete(root.Right, succ.Val)
	}
	return root
}
