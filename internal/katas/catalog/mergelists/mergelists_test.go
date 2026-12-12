package mergelists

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

func TestMerge(t *testing.T) {
	cases := []struct{ a, b, want []int }{
		{[]int{1, 2, 4}, []int{1, 3, 4}, []int{1, 1, 2, 3, 4, 4}},
		{[]int{}, []int{}, []int{}},
		{[]int{}, []int{0}, []int{0}},
		{[]int{5, 6}, []int{1}, []int{1, 5, 6}},
	}
	for _, c := range cases {
		if got := values(Merge(build(c.a...), build(c.b...))); !slices.Equal(got, c.want) {
			t.Errorf("Merge(%v, %v) = %v; want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestSortList(t *testing.T) {
	cases := []struct{ in, want []int }{
		{[]int{4, 2, 1, 3}, []int{1, 2, 3, 4}},
		{[]int{-1, 5, 3, 4, 0}, []int{-1, 0, 3, 4, 5}},
		{[]int{}, []int{}},
		{[]int{1}, []int{1}},
		{[]int{2, 1}, []int{1, 2}},
		{[]int{3, 1, 3, 1}, []int{1, 1, 3, 3}},
	}
	for _, c := range cases {
		if got := values(SortList(build(c.in...))); !slices.Equal(got, c.want) {
			t.Errorf("SortList(%v) = %v; want %v", c.in, got, c.want)
		}
	}
}
