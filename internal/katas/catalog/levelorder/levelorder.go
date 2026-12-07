// Package levelorder is the BFS on a tree kata.
package levelorder

// TreeNode is a binary tree node.
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// LevelOrder returns values level by level, left to right.
// Template: queue := []*TreeNode{root}; for len(queue) > 0 { size := len(queue); process exactly size nodes }.
func LevelOrder(root *TreeNode) [][]int {
	out := [][]int{}
	if root == nil {
		return out
	}
	queue := []*TreeNode{root}
	for len(queue) > 0 {
		size := len(queue)
		level := make([]int, 0, size)
		for _, n := range queue[:size] {
			level = append(level, n.Val)
			if n.Left != nil {
				queue = append(queue, n.Left)
			}
			if n.Right != nil {
				queue = append(queue, n.Right)
			}
		}
		queue = queue[size:]
		out = append(out, level)
	}
	return out
}

// RightSideView returns the last value of each level, top to bottom.
func RightSideView(root *TreeNode) []int {
	out := []int{}
	for _, level := range LevelOrder(root) {
		out = append(out, level[len(level)-1])
	}
	return out
}

// ZigzagLevelOrder is LevelOrder with every other level (the second, fourth, ...) reversed.
func ZigzagLevelOrder(root *TreeNode) [][]int {
	levels := LevelOrder(root)
	for i := 1; i < len(levels); i += 2 {
		l := levels[i]
		for a, b := 0, len(l)-1; a < b; a, b = a+1, b-1 {
			l[a], l[b] = l[b], l[a]
		}
	}
	return levels
}
