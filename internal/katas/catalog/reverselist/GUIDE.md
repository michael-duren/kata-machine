# Reverse a linked list (`reverse-list`)

## What it is for

Turning a singly linked list around in place by re-pointing every `Next`. It shows up on its own, and as a building
block: reorder list, palindrome list, reverse in k-groups, and reverse a sublist all reverse some stretch of nodes.

## Spot it

- "Reverse a linked list" (iteratively and recursively).
- "Reverse between positions left and right", "reverse nodes in k-group".
- "Reorder list" / "palindrome linked list": find the middle, reverse the second half, then compare or weave.

## The idea

Walk the list with two pointers: `prev` (the already-reversed part, initially nil) and `cur` (the next node to flip).
For each node: save `next := cur.Next` (or you lose the rest of the list), point `cur.Next = prev`, then step both
forward: `prev = cur`, `cur = next`. When `cur` is nil, `prev` is the new head.

Recursive version: reverse everything after `head`, which returns the new head (the old tail). Then `head.Next` is
the last node of that reversed part, so hook `head` after it: `head.Next.Next = head`, and cut `head.Next = nil`.
Base case: an empty list or a single node is already reversed.

Reverse between `left` and `right` (1-indexed): use a dummy node before the head so `left = 1` is not a special case.
Walk `before` to the node just before position `left`. Then repeatedly take the node right after the first node of the
sublist and move it to the front of the sublist (just after `before`), `right-left` times. ("Head insertion".)

## Steps

Iterative: `var prev *ListNode`; `for cur := head; cur != nil; { next := cur.Next; cur.Next = prev; prev = cur;
cur = next }`; return `prev`.

Recursive: if `head == nil || head.Next == nil` return head; `newHead := ReverseRecursive(head.Next)`;
`head.Next.Next = head`; `head.Next = nil`; return `newHead`.

Between: `dummy := &ListNode{Next: head}`; `before := dummy`, step `left-1` times; `first := before.Next`; repeat
`right-left` times: `moved := first.Next; first.Next = moved.Next; moved.Next = before.Next; before.Next = moved`.
Return `dummy.Next`.

## Example

`1 -> 2 -> 3`: prev=nil, cur=1: 1 points to nil, prev=1. cur=2: 2 points to 1. cur=3: 3 points to 2. Head is 3:
`3 -> 2 -> 1`.
Between 2 and 4 on `1 2 3 4 5`: before = 1, first = 2. Move 3 to the front: `1 3 2 4 5`. Move 4: `1 4 3 2 5`.

## Complexity

O(n) time. O(1) space iteratively, O(n) call stack recursively.

## Pitfalls

- Overwriting `cur.Next` before saving it.
- Returning `head` instead of `prev` at the end.
- Recursive version: forgetting `head.Next = nil` leaves a two-node cycle at the end.
- Reverse between without a dummy node: `left = 1` needs special handling.

## In this drill

- `ListNode`: provided node type with `Val` and `Next`.
- `Reverse(head)`: reverse the list iteratively and return the new head.
- `ReverseRecursive(head)`: the same, recursively.
- `ReverseBetween(head, left, right)`: reverse only positions `left..right` (1-indexed, inclusive); return the head.
