package removenth

import (
	"slices"
	"testing"
)

func build(vals ...int) *ListNode {
	dummy := &ListNode{}
	cur := dummy
	for _, v := range vals {
		cur.Next = &ListNode{Val: v}
		cur = cur.Next
	}
	return dummy.Next
}

func values(head *ListNode) []int {
	out := []int{}
	for n := head; n != nil && len(out) < 1000; n = n.Next {
		out = append(out, n.Val)
	}
	return out
}

func TestRemoveNthFromEnd(t *testing.T) {
	cases := []struct {
		in   []int
		n    int
		want []int
	}{
		{[]int{1, 2, 3, 4, 5}, 2, []int{1, 2, 3, 5}},
		{[]int{1}, 1, []int{}},
		{[]int{1, 2}, 1, []int{1}},
		{[]int{1, 2}, 2, []int{2}},
		{[]int{1, 2, 3}, 3, []int{2, 3}},
	}
	for _, c := range cases {
		if got := values(RemoveNthFromEnd(build(c.in...), c.n)); !slices.Equal(got, c.want) {
			t.Errorf("RemoveNthFromEnd(%v, %d) = %v; want %v", c.in, c.n, got, c.want)
		}
	}
}
