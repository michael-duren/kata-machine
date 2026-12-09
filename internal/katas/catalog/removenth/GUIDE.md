# Dummy node + gap pointers (`gap-pointers`)

## What it is for

Reaching the k-th node from the **end** of a singly linked list in one pass, and deleting it cleanly. Two pointers
start together, one gets a head start of n steps, then both move until the leader falls off the end; the follower is
then right where you need it.

## Spot it

- "Remove the n-th node from the end of the list".
- "Find the k-th node from the end", "rotate list by k".
- Any deletion where the node to delete might be the head (use a dummy).

## The idea

To delete a node you need the node **before** it, so you can do `prev.Next = prev.Next.Next`. A dummy node in front
of the head means even the head has a "before" node, so deleting the head is not a special case.

Gap pointers: start `fast` and `slow` both at the dummy. Move `fast` ahead `n+1` steps. Now there are exactly n nodes
strictly between `slow` and `fast`. Move both one step at a time until `fast` is nil. At that point `slow` sits just
before the n-th node from the end. Unlink `slow.Next` and return `dummy.Next`.

## Steps

1. `dummy := &ListNode{Next: head}`; `slow, fast := dummy, dummy`.
2. Repeat `n+1` times: `fast = fast.Next`.
3. While `fast != nil`: `slow = slow.Next`, `fast = fast.Next`.
4. `slow.Next = slow.Next.Next`.
5. Return `dummy.Next`.

## Example

`1 -> 2 -> 3 -> 4 -> 5`, n = 2 (remove 4). fast moves 3 steps from dummy: at 3. Then both move until fast is nil:
slow 1,2,3 and fast 4,5,nil. slow is 3; unlink 4. Result `1 2 3 5`.
`[1]`, n = 1: fast moves 2 steps to nil immediately; slow is the dummy; unlink 1; return nil (an empty list).

## Complexity

O(n) time in one pass, O(1) space.

## Pitfalls

- Moving `fast` only n steps leaves `slow` **on** the target instead of before it.
- Returning `head` instead of `dummy.Next`: wrong when the head was removed.
- Without the dummy, removing the head (n = length) needs a special case.

## In this drill

- `ListNode`: provided node type.
- `RemoveNthFromEnd(head, n)`: delete the n-th node from the end (1-indexed, n is always valid) and return the head.
