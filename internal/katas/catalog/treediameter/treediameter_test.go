package treediameter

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

func TestDiameter(t *testing.T) {
	cases := []struct {
		vals []int
		want int
	}{
		{[]int{1, 2, 3, 4, 5}, 3},
		{[]int{1, 2}, 1},
		{[]int{1}, 0},
		{nil, 0},
		{[]int{1, 2, null, 3, 4, 5, null, null, 6, 7, null, null, 8}, 6},
	}
	for _, c := range cases {
		if got := Diameter(tree(c.vals...)); got != c.want {
			t.Errorf("Diameter(%v) = %d; want %d", c.vals, got, c.want)
		}
	}
}

func TestMaxPathSum(t *testing.T) {
	cases := []struct {
		vals []int
		want int
	}{
		{[]int{1, 2, 3}, 6},
		{[]int{-10, 9, 20, null, null, 15, 7}, 42},
		{[]int{-3}, -3},
		{[]int{2, -1}, 2},
		{[]int{-2, -1}, -1},
	}
	for _, c := range cases {
		if got := MaxPathSum(tree(c.vals...)); got != c.want {
			t.Errorf("MaxPathSum(%v) = %d; want %d", c.vals, got, c.want)
		}
	}
}

func TestGoodNodes(t *testing.T) {
	cases := []struct {
		vals []int
		want int
	}{
		{[]int{3, 1, 4, 3, null, 1, 5}, 4},
		{[]int{3, 3, null, 4, 2}, 3},
		{[]int{1}, 1},
		{nil, 0},
		{[]int{-1, -2, -1}, 2},
	}
	for _, c := range cases {
		if got := GoodNodes(tree(c.vals...)); got != c.want {
			t.Errorf("GoodNodes(%v) = %d; want %d", c.vals, got, c.want)
		}
	}
}
