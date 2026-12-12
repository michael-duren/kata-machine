package validbst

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

func TestIsValidBST(t *testing.T) {
	cases := []struct {
		vals []int
		want bool
	}{
		{[]int{2, 1, 3}, true},
		{[]int{5, 1, 4, null, null, 3, 6}, false},
		{[]int{5, 4, 6, null, null, 3, 7}, false},
		{[]int{2, 2, 2}, false},
		{[]int{10, 5, 15, 2, 7, 12, 20}, true},
		{[]int{1}, true},
		{nil, true},
		{[]int{math.MaxInt}, true},
		{[]int{0, null, -1}, false},
		{[]int{3, 1, 5, null, null, 4, 6}, true},
	}
	for _, c := range cases {
		if got := IsValidBST(tree(c.vals...)); got != c.want {
			t.Errorf("IsValidBST(%v) = %v; want %v", c.vals, got, c.want)
		}
	}
}

func TestKthSmallest(t *testing.T) {
	root := tree(5, 3, 6, 2, 4, null, null, 1)
	for k := 1; k <= 6; k++ {
		if got := KthSmallest(root, k); got != k {
			t.Errorf("KthSmallest(%d) = %d", k, got)
		}
	}
}
