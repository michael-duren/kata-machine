package lca

import (
	"math"
	"testing"
)

const null = math.MinInt

func tree(vals ...int) *TreeNode {
	if len(vals) == 0 || vals[0] == null {
		return nil
	}
	root := &TreeNode{Val: vals[0]}
	queue := []*TreeNode{root}
	for i := 1; i < len(vals); i += 2 {
		n := queue[0]
		queue = queue[1:]
		if vals[i] != null {
			n.Left = &TreeNode{Val: vals[i]}
			queue = append(queue, n.Left)
		}
		if i+1 < len(vals) && vals[i+1] != null {
			n.Right = &TreeNode{Val: vals[i+1]}
			queue = append(queue, n.Right)
		}
	}
	return root
}

func find(n *TreeNode, v int) *TreeNode {
	if n == nil || n.Val == v {
		return n
	}
	if l := find(n.Left, v); l != nil {
		return l
	}
	return find(n.Right, v)
}

func TestLowestCommonAncestor(t *testing.T) {
	root := tree(3, 5, 1, 6, 2, 0, 8, null, null, 7, 4)
	cases := []struct{ p, q, want int }{{5, 1, 3}, {5, 4, 5}, {7, 4, 2}, {6, 4, 5}, {0, 8, 1}, {3, 3, 3}}
	for _, c := range cases {
		got := LowestCommonAncestor(root, find(root, c.p), find(root, c.q))
		if got == nil || got.Val != c.want {
			t.Errorf("LCA(%d, %d) = %v; want %d", c.p, c.q, got, c.want)
		}
	}
}

func TestLowestCommonAncestorBST(t *testing.T) {
	root := tree(6, 2, 8, 0, 4, 7, 9, null, null, 3, 5)
	cases := []struct{ p, q, want int }{{2, 8, 6}, {2, 4, 2}, {3, 5, 4}, {7, 9, 8}, {0, 5, 2}}
	for _, c := range cases {
		got := LowestCommonAncestorBST(root, find(root, c.p), find(root, c.q))
		if got == nil || got.Val != c.want {
			t.Errorf("LCA BST(%d, %d) = %v; want %d", c.p, c.q, got, c.want)
		}
	}
}
