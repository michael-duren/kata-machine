// Package removenth is the gap two pointers on a linked list kata.
package removenth

// ListNode is a singly linked list node.
type ListNode struct {
	Val  int
	Next *ListNode
}

// RemoveNthFromEnd deletes the n-th node from the end (1-indexed, n is valid) and returns the head.
// Template: dummy before head; advance fast n+1 steps; move both until fast is nil; slow.Next is the target.
func RemoveNthFromEnd(head *ListNode, n int) *ListNode {
	dummy := &ListNode{Next: head}
	slow, fast := dummy, dummy
	for range n + 1 {
		fast = fast.Next
	}
	for fast != nil {
		slow, fast = slow.Next, fast.Next
	}
	slow.Next = slow.Next.Next
	return dummy.Next
}
