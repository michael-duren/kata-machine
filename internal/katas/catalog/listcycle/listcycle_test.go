package listcycle

import "testing"

func withCycle(vals []int, pos int) (*ListNode, *ListNode) {
	var nodes []*ListNode
	for _, v := range vals {
		nodes = append(nodes, &ListNode{Val: v})
	}
	for i := 0; i+1 < len(nodes); i++ {
		nodes[i].Next = nodes[i+1]
	}
	if len(nodes) == 0 {
		return nil, nil
	}
	if pos < 0 {
		return nodes[0], nil
	}
	nodes[len(nodes)-1].Next = nodes[pos]
	return nodes[0], nodes[pos]
}

func TestCycle(t *testing.T) {
	cases := []struct {
		vals []int
		pos  int
	}{
		{[]int{3, 2, 0, -4}, 1},
		{[]int{1, 2}, 0},
		{[]int{1}, 0},
		{[]int{1}, -1},
		{[]int{1, 2, 3, 4, 5}, -1},
		{[]int{1, 2, 3, 4, 5, 6}, 5},
		{nil, -1},
	}
	for _, c := range cases {
		head, start := withCycle(c.vals, c.pos)
		if got := HasCycle(head); got != (c.pos >= 0) {
			t.Errorf("HasCycle(%v pos=%d) = %v", c.vals, c.pos, got)
		}
		if got := CycleStart(head); got != start {
			t.Errorf("CycleStart(%v pos=%d) wrong node", c.vals, c.pos)
		}
	}
}

func TestMiddle(t *testing.T) {
	cases := []struct {
		vals []int
		want int
	}{
		{[]int{1, 2, 3, 4, 5}, 3},
		{[]int{1, 2, 3, 4, 5, 6}, 4},
		{[]int{1}, 1},
		{[]int{1, 2}, 2},
	}
	for _, c := range cases {
		head, _ := withCycle(c.vals, -1)
		if got := Middle(head); got == nil || got.Val != c.want {
			t.Errorf("Middle(%v) = %v; want %d", c.vals, got, c.want)
		}
	}
	if Middle(nil) != nil {
		t.Error("Middle(nil) != nil")
	}
}
