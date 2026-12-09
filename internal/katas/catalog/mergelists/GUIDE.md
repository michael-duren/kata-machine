# Dummy-head merge and list merge sort (`dummy-merge`)

## What it is for

Building a new list node by node without special-casing the first node. A **dummy** (sentinel) node sits in front of
the result; you always append after `tail`, and at the end the real head is `dummy.Next`. Merging two sorted lists is
the classic use, and merge sort on a list (Sort List) is that merge plus "split at the middle".

## Spot it

- "Merge two sorted lists", "merge k sorted lists" (merge pairwise, or with a heap).
- "Add two numbers" stored as lists, "partition list": any time you build an output list.
- "Sort a linked list in O(n log n)": merge sort, since lists cannot be indexed for quicksort.

## The idea

Merge: compare the two heads, attach the smaller one to `tail`, advance that list, advance `tail`. When one list runs
out, the other is already sorted: attach the whole remainder in one step. You never allocate new nodes; you re-link
the existing ones.

Merge sort on a list:
1. A list with 0 or 1 nodes is sorted.
2. Find the middle with slow/fast pointers, and cut the list in two (set the node before the second half's
   `Next = nil`). Start `fast` at `head.Next` so that for 2 nodes the split is 1 + 1, not 2 + 0 (which recurses
   forever).
3. Sort each half recursively, then merge them.

## Steps

Merge: `dummy := &ListNode{}`; `tail := dummy`; while both are non-nil: attach the smaller (`<=` keeps it stable),
advance; then `tail.Next` = whichever is non-nil; return `dummy.Next`.

SortList: if `head == nil || head.Next == nil` return head; `slow, fast := head, head.Next`; while
`fast != nil && fast.Next != nil` { `slow = slow.Next`; `fast = fast.Next.Next` }; `second := slow.Next`;
`slow.Next = nil`; return `Merge(SortList(head), SortList(second))`.

## Example

Merge `1 -> 3 -> 5` and `2 -> 4`: take 1, 2, 3, 4, then attach the rest `5`. Result `1 2 3 4 5`.
Sort `4 2 1 3`: split into `4 2` and `1 3`; each sorts to `2 4` and `1 3`; merge gives `1 2 3 4`.

## Complexity

Merge: O(n + m) time, O(1) extra space. SortList: O(n log n) time, O(log n) recursion depth.

## Pitfalls

- Forgetting to attach the leftover list after the loop.
- Forgetting to advance `tail`.
- SortList: not cutting the list (`slow.Next = nil`) causes infinite recursion; starting `fast` at `head` with two nodes
  also never splits.

## In this drill

- `ListNode`: provided node type.
- `Merge(a, b)`: splice two ascending lists into one ascending list and return its head.
- `SortList(head)`: sort the list ascending with merge sort and return the new head.
