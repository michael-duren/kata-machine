// Package listcycle is the fast/slow pointers (Floyd) kata.
package listcycle

// ListNode is a singly linked list node.
type ListNode struct {
	Val  int
	Next *ListNode
}

// HasCycle reports whether the list loops back on itself.
// Template: slow moves 1, fast moves 2; they meet iff there is a cycle.
func HasCycle(head *ListNode) bool {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow, fast = slow.Next, fast.Next.Next
		if slow == fast {
			return true
		}
	}
	return false
}

// CycleStart returns the node where the cycle begins, or nil.
// After slow and fast meet, restart one pointer at head; stepping both by 1 they meet at the cycle start.
func CycleStart(head *ListNode) *ListNode {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow, fast = slow.Next, fast.Next.Next
		if slow == fast {
			for p := head; ; p, slow = p.Next, slow.Next {
				if p == slow {
					return p
				}
			}
		}
	}
	return nil
}

// Middle returns the middle node, the second of the two middles for even lengths, or nil for an empty list.
func Middle(head *ListNode) *ListNode {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow, fast = slow.Next, fast.Next.Next
	}
	return slow
}
