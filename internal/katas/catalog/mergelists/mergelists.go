// Package mergelists is the dummy head node merge kata.
package mergelists

// ListNode is a singly linked list node.
type ListNode struct {
	Val  int
	Next *ListNode
}

// Merge splices two ascending lists into one ascending list and returns its head.
// Template: dummy := &ListNode{}; tail := dummy; attach the smaller head each step; attach the leftover.
func Merge(a, b *ListNode) *ListNode {
	dummy := &ListNode{}
	tail := dummy
	for a != nil && b != nil {
		if a.Val <= b.Val {
			tail.Next, a = a, a.Next
		} else {
			tail.Next, b = b, b.Next
		}
		tail = tail.Next
	}
	if a != nil {
		tail.Next = a
	} else {
		tail.Next = b
	}
	return dummy.Next
}

// SortList sorts the list ascending with merge sort: split at the middle (fast/slow), sort halves, Merge.
func SortList(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return head
	}
	slow, fast := head, head.Next
	for fast != nil && fast.Next != nil {
		slow, fast = slow.Next, fast.Next.Next
	}
	second := slow.Next
	slow.Next = nil
	return Merge(SortList(head), SortList(second))
}
