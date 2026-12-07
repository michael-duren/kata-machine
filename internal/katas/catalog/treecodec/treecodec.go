// Package treecodec is the tree serialize/deserialize kata.
package treecodec

import (
	"strconv"
	"strings"
)

// TreeNode is a binary tree node.
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// Serialize encodes the tree as a string that Deserialize can rebuild; any format works.
// Template: preorder with a marker such as "#" for nil, comma separated.
func Serialize(root *TreeNode) string {
	var parts []string
	var dfs func(*TreeNode)
	dfs = func(n *TreeNode) {
		if n == nil {
			parts = append(parts, "#")
			return
		}
		parts = append(parts, strconv.Itoa(n.Val))
		dfs(n.Left)
		dfs(n.Right)
	}
	dfs(root)
	return strings.Join(parts, ",")
}

// Deserialize rebuilds a tree from Serialize's output, consuming tokens in the same preorder.
func Deserialize(data string) *TreeNode {
	tokens := strings.Split(data, ",")
	i := 0
	var build func() *TreeNode
	build = func() *TreeNode {
		tok := tokens[i]
		i++
		if tok == "#" {
			return nil
		}
		v, _ := strconv.Atoi(tok)
		return &TreeNode{Val: v, Left: build(), Right: build()}
	}
	return build()
}
