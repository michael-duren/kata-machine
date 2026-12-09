# Fast and slow pointers (`fast-slow`)

## What it is for

Detecting a cycle in a linked list (or any "next" function), finding where the cycle starts, and finding the middle
node, all in O(1) extra space. Two pointers move at different speeds: `slow` one step, `fast` two steps.

## Spot it

- "Does this linked list have a cycle?", "where does the cycle begin?".
- "Find the duplicate number" in an array where `nums[i]` acts as a next pointer (Floyd's algorithm on indices).
- "Middle of the linked list" (also the first step of reorder list, palindrome list and list merge sort).
- "Happy number": repeated application of a function either reaches 1 or cycles.

## The idea

**Cycle**: if there is no cycle, `fast` reaches the end (nil). If there is one, both pointers end up inside it, and
since `fast` gains one node per step on `slow`, it must eventually land exactly on `slow`. They meet iff there is a
cycle.

**Cycle start**: after they meet, put one pointer back at `head` and move both one step at a time; they meet again at
the first node of the cycle. Why: if the distance from the head to the cycle start is `a` and they met `b` steps into
the cycle (cycle length `c`), then `slow` walked `a+b` and `fast` walked `2(a+b)`, so `a+b` is a multiple of `c`.
Walking `a` more steps from the meeting point therefore lands on the cycle start, the same spot reached by walking `a`
steps from the head.

**Middle**: when `fast` reaches the end, `slow` is halfway. Starting both at `head` and looping while
`fast != nil && fast.Next != nil` gives the **second** middle for even lengths.

## Steps

HasCycle: `slow, fast := head, head`; while `fast != nil && fast.Next != nil`: `slow = slow.Next`,
`fast = fast.Next.Next`; if `slow == fast` return true. Return false.

CycleStart: same loop; on meeting, `p := head`; while `p != slow` { `p = p.Next`; `slow = slow.Next` }; return `p`.
If the loop ends without meeting, return nil.

Middle: same loop without the meeting check; return `slow`.

## Example

`1 -> 2 -> 3 -> 4 -> 5 -> (back to 3)`: slow 1,2,3,4; fast 1,3,5,4: they meet at 4. Restart p at 1: p 1,2,3 and slow
4,5,3: meet at 3, the cycle start.
Middle of `1 2 3 4 5` is 3; of `1 2 3 4 5 6` is 4.

## Complexity

O(n) time, O(1) space.

## Pitfalls

- Checking `slow == fast` before moving (they start equal at the head).
- Not guarding `fast.Next != nil` before `fast.Next.Next` (nil pointer dereference).
- Comparing node values instead of node pointers: different nodes can hold the same value.

## In this drill

- `ListNode`: provided node type.
- `HasCycle(head)`: whether the list loops back on itself.
- `CycleStart(head)`: the node where the cycle begins, or nil if there is no cycle.
- `Middle(head)`: the middle node (the second middle for even lengths), or nil for an empty list.
