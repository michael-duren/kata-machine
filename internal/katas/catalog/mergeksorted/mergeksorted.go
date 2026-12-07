// Package mergeksorted is the k-way merge with a heap kata.
package mergeksorted

import "container/heap"

// MergeK merges k ascending slices into one ascending slice.
// Template: heap of (value, list, index) seeded with each head; pop the min, push that list's next element.
func MergeK(lists [][]int) []int {
	h := &cursors{}
	for i, l := range lists {
		if len(l) > 0 {
			heap.Push(h, cursor{l[0], i, 0})
		}
	}
	out := []int{}
	for h.Len() > 0 {
		c := heap.Pop(h).(cursor)
		out = append(out, c.val)
		if c.idx+1 < len(lists[c.list]) {
			heap.Push(h, cursor{lists[c.list][c.idx+1], c.list, c.idx + 1})
		}
	}
	return out
}

// KthSmallestMatrix returns the k-th smallest (1-indexed) value of a matrix whose rows and columns are ascending.
func KthSmallestMatrix(grid [][]int, k int) int {
	h := &cursors{}
	for i, row := range grid {
		heap.Push(h, cursor{row[0], i, 0})
	}
	for range k - 1 {
		c := heap.Pop(h).(cursor)
		if c.idx+1 < len(grid[c.list]) {
			heap.Push(h, cursor{grid[c.list][c.idx+1], c.list, c.idx + 1})
		}
	}
	return (*h)[0].val
}

type cursor struct{ val, list, idx int }

type cursors []cursor

func (c cursors) Len() int           { return len(c) }
func (c cursors) Less(i, j int) bool { return c[i].val < c[j].val }
func (c cursors) Swap(i, j int)      { c[i], c[j] = c[j], c[i] }
func (c *cursors) Push(x any)        { *c = append(*c, x.(cursor)) }
func (c *cursors) Pop() any {
	old := *c
	x := old[len(old)-1]
	*c = old[:len(old)-1]
	return x
}
