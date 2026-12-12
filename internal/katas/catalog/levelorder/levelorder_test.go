package levelorder

import (
	"math"
	"reflect"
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

func TestLevelOrder(t *testing.T) {
	cases := []struct {
		vals []int
		want [][]int
	}{
		{[]int{3, 9, 20, null, null, 15, 7}, [][]int{{3}, {9, 20}, {15, 7}}},
		{[]int{1}, [][]int{{1}}},
		{[]int{1, 2, 3, 4, null, null, 5}, [][]int{{1}, {2, 3}, {4, 5}}},
	}
	for _, c := range cases {
		if got := LevelOrder(tree(c.vals...)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("LevelOrder(%v) = %v; want %v", c.vals, got, c.want)
		}
	}
	if got := LevelOrder(nil); len(got) != 0 {
		t.Errorf("LevelOrder(nil) = %v", got)
	}
}

func TestRightSideView(t *testing.T) {
	cases := []struct{ vals, want []int }{
		{[]int{1, 2, 3, null, 5, null, 4}, []int{1, 3, 4}},
		{[]int{1, 2, 3, 4}, []int{1, 3, 4}},
		{[]int{1, null, 3}, []int{1, 3}},
		{nil, []int{}},
	}
	for _, c := range cases {
		if got := RightSideView(tree(c.vals...)); !slices.Equal(got, c.want) {
			t.Errorf("RightSideView(%v) = %v; want %v", c.vals, got, c.want)
		}
	}
}

func TestZigzag(t *testing.T) {
	got := ZigzagLevelOrder(tree(1, 2, 3, 4, 5, 6, 7))
	want := [][]int{{1}, {3, 2}, {4, 5, 6, 7}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ZigzagLevelOrder = %v; want %v", got, want)
	}
	got = ZigzagLevelOrder(tree(1, 2, 3, 4, null, null, 5, 6, null, null, 7))
	want = [][]int{{1}, {3, 2}, {4, 5}, {7, 6}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ZigzagLevelOrder (4 levels) = %v; want %v", got, want)
	}
	if got := ZigzagLevelOrder(nil); len(got) != 0 {
		t.Errorf("ZigzagLevelOrder(nil) = %v", got)
	}
}
