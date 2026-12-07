package treecodec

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

func same(a, b *TreeNode) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Val == b.Val && same(a.Left, b.Left) && same(a.Right, b.Right)
}

func TestRoundTrip(t *testing.T) {
	cases := [][]int{
		{1, 2, 3, null, null, 4, 5},
		{},
		{1},
		{-1, 0, 1},
		{5, 4, 7, 3, null, 2, null, -1, null, 9},
		{10, null, 20, null, 30},
	}
	for _, vals := range cases {
		root := tree(vals...)
		if got := Deserialize(Serialize(root)); !same(got, root) {
			t.Errorf("round trip of %v failed: %q", vals, Serialize(root))
		}
	}
}
