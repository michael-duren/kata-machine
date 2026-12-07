package treedepth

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

func TestDepths(t *testing.T) {
	cases := []struct {
		vals          []int
		maxD, minD    int
		balanced, sym bool
	}{
		{[]int{3, 9, 20, null, null, 15, 7}, 3, 2, true, false},
		{[]int{1, 2, 2, 3, 3, null, null, 4, 4}, 4, 2, false, false},
		{[]int{1, 2, 2, 3, 4, 4, 3}, 3, 3, true, true},
		{[]int{2, null, 3, null, 4, null, 5, null, 6}, 5, 5, false, false},
		{[]int{1}, 1, 1, true, true},
		{nil, 0, 0, true, true},
	}
	for _, c := range cases {
		root := tree(c.vals...)
		if got := MaxDepth(root); got != c.maxD {
			t.Errorf("MaxDepth(%v) = %d; want %d", c.vals, got, c.maxD)
		}
		if got := MinDepth(root); got != c.minD {
			t.Errorf("MinDepth(%v) = %d; want %d", c.vals, got, c.minD)
		}
		if got := IsBalanced(root); got != c.balanced {
			t.Errorf("IsBalanced(%v) = %v; want %v", c.vals, got, c.balanced)
		}
		if got := IsSymmetric(root); got != c.sym {
			t.Errorf("IsSymmetric(%v) = %v; want %v", c.vals, got, c.sym)
		}
	}
}
