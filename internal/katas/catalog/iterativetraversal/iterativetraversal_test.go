package iterativetraversal

import (
	"math"
	"slices"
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

func TestTraversals(t *testing.T) {
	cases := []struct {
		vals          []int
		pre, in, post []int
	}{
		{[]int{1, 2, 3, 4, 5, null, 6}, []int{1, 2, 4, 5, 3, 6}, []int{4, 2, 5, 1, 3, 6}, []int{4, 5, 2, 6, 3, 1}},
		{[]int{1, null, 2, 3}, []int{1, 2, 3}, []int{1, 3, 2}, []int{3, 2, 1}},
		{[]int{7}, []int{7}, []int{7}, []int{7}},
		{nil, []int{}, []int{}, []int{}},
	}
	for _, c := range cases {
		check := func(name string, got, want []int) {
			if len(got) == 0 && len(want) == 0 {
				return
			}
			if !slices.Equal(got, want) {
				t.Errorf("%s(%v) = %v; want %v", name, c.vals, got, want)
			}
		}
		check("PreorderIterative", PreorderIterative(tree(c.vals...)), c.pre)
		check("InorderIterative", InorderIterative(tree(c.vals...)), c.in)
		check("PostorderIterative", PostorderIterative(tree(c.vals...)), c.post)
	}
}
