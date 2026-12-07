// Package reverselist is the linked list pointer reversal kata.
package reverselist

// ListNode is a singly linked list node.
type ListNode struct {
	Val  int
	Next *ListNode
}

// Reverse reverses the list iteratively and returns the new head.
// Template: prev = nil; for cur != nil { next := cur.Next; cur.Next = prev; prev, cur = cur, next }.
func Reverse(head *ListNode) *ListNode {
	var prev *ListNode
	for cur := head; cur != nil; {
		next := cur.Next
		cur.Next = prev
		prev, cur = cur, next
	}
	return prev
}

// ReverseRecursive reverses the list recursively and returns the new head.
func ReverseRecursive(head *ListNode) *ListNode {
	if head == nil || head.Next == nil {
		return head
	}
	newHead := ReverseRecursive(head.Next)
	head.Next.Next = head
	head.Next = nil
	return newHead
}

// ReverseBetween reverses positions left..right (1-indexed, inclusive) and returns the head.
func ReverseBetween(head *ListNode, left, right int) *ListNode {
	dummy := &ListNode{Next: head}
	before := dummy
	for range left - 1 {
		before = before.Next
	}
	cur := before.Next
	for range right - left {
		next := cur.Next
		cur.Next = next.Next
		next.Next = before.Next
		before.Next = next
	}
	return dummy.Next
}
