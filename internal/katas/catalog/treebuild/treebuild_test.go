package treebuild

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

func TestBuildTree(t *testing.T) {
	cases := []struct{ pre, in, want []int }{
		{[]int{3, 9, 20, 15, 7}, []int{9, 3, 15, 20, 7}, []int{3, 9, 20, null, null, 15, 7}},
		{[]int{-1}, []int{-1}, []int{-1}},
		{[]int{1, 2, 3}, []int{3, 2, 1}, []int{1, 2, null, 3}},
		{[]int{}, []int{}, []int{}},
	}
	for _, c := range cases {
		if got := BuildTree(c.pre, c.in); !same(got, tree(c.want...)) {
			t.Errorf("BuildTree(%v, %v) wrong", c.pre, c.in)
		}
	}
}

func TestSortedArrayToBST(t *testing.T) {
	got := SortedArrayToBST([]int{-10, -3, 0, 5, 9})
	if !same(got, tree(0, -10, 5, null, -3, null, 9)) {
		t.Error("SortedArrayToBST([-10 -3 0 5 9]) wrong shape")
	}
	if SortedArrayToBST(nil) != nil {
		t.Error("SortedArrayToBST(nil) != nil")
	}
}
