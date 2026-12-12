package reverselist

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

func TestReverse(t *testing.T) {
	for name, fn := range map[string]func(*ListNode) *ListNode{"Reverse": Reverse, "ReverseRecursive": ReverseRecursive} {
		cases := []struct{ in, want []int }{
			{[]int{1, 2, 3, 4, 5}, []int{5, 4, 3, 2, 1}},
			{[]int{1, 2}, []int{2, 1}},
			{[]int{1}, []int{1}},
			{[]int{}, []int{}},
		}
		for _, c := range cases {
			if got := values(fn(build(c.in...))); !slices.Equal(got, c.want) {
				t.Errorf("%s(%v) = %v; want %v", name, c.in, got, c.want)
			}
		}
	}
}

func TestReverseBetween(t *testing.T) {
	cases := []struct {
		in          []int
		left, right int
		want        []int
	}{
		{[]int{1, 2, 3, 4, 5}, 2, 4, []int{1, 4, 3, 2, 5}},
		{[]int{5}, 1, 1, []int{5}},
		{[]int{1, 2, 3}, 1, 3, []int{3, 2, 1}},
		{[]int{1, 2, 3}, 1, 2, []int{2, 1, 3}},
		{[]int{1, 2, 3, 4, 5}, 3, 5, []int{1, 2, 5, 4, 3}},
		{[]int{1, 2, 3}, 2, 2, []int{1, 2, 3}},
	}
	for _, c := range cases {
		if got := values(ReverseBetween(build(c.in...), c.left, c.right)); !slices.Equal(got, c.want) {
			t.Errorf("ReverseBetween(%v, %d, %d) = %v; want %v", c.in, c.left, c.right, got, c.want)
		}
	}
}
