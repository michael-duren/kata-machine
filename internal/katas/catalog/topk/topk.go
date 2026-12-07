// Package topk is the size-k heap kata.
package topk

import (
	"container/heap"
	"slices"
)

// TopKFrequent returns the k most frequent values, most frequent first; frequencies in tests are distinct.
// Template: count, then keep a min-heap of size k keyed by count (push, pop when len > k), then drain in reverse.
func TopKFrequent(nums []int, k int) []int {
	count := map[int]int{}
	for _, v := range nums {
		count[v]++
	}
	h := &pairs{}
	for v, c := range count {
		heap.Push(h, pair{v, c})
		if h.Len() > k {
			heap.Pop(h)
		}
	}
	out := make([]int, h.Len())
	for i := len(out) - 1; i >= 0; i-- {
		out[i] = heap.Pop(h).(pair).val
	}
	return out
}

// KClosest returns the k points closest to the origin, ordered nearest first; distances in tests are distinct.
func KClosest(points [][2]int, k int) [][2]int {
	sorted := slices.Clone(points)
	slices.SortFunc(sorted, func(a, b [2]int) int {
		return (a[0]*a[0] + a[1]*a[1]) - (b[0]*b[0] + b[1]*b[1])
	})
	return sorted[:k]
}

type pair struct{ val, count int }

type pairs []pair

func (p pairs) Len() int           { return len(p) }
func (p pairs) Less(i, j int) bool { return p[i].count < p[j].count }
func (p pairs) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }
func (p *pairs) Push(x any)        { *p = append(*p, x.(pair)) }
func (p *pairs) Pop() any {
	old := *p
	x := old[len(old)-1]
	*p = old[:len(old)-1]
	return x
}
