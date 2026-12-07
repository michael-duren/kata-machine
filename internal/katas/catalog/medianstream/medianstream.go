// Package medianstream is the two heaps kata.
package medianstream

import "container/heap"

// MedianFinder tracks the running median of a stream of ints.
type MedianFinder struct {
	low  *maxHeap
	high *minHeap
}

// New returns an empty MedianFinder.
func New() *MedianFinder {
	return &MedianFinder{low: &maxHeap{}, high: &minHeap{}}
}

// Add inserts num. Template: push to low (max-heap), move low's top to high, rebalance so len(low) >= len(high).
func (m *MedianFinder) Add(num int) {
	heap.Push(m.low, num)
	heap.Push(m.high, heap.Pop(m.low))
	if m.high.Len() > m.low.Len() {
		heap.Push(m.low, heap.Pop(m.high))
	}
}

// Median returns the median of everything added so far; it assumes at least one Add.
func (m *MedianFinder) Median() float64 {
	if m.low.Len() > m.high.Len() {
		return float64(m.low.minHeap[0])
	}
	return float64(m.low.minHeap[0]+(*m.high)[0]) / 2
}

type minHeap []int

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x any)        { *h = append(*h, x.(int)) }
func (h *minHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

type maxHeap struct{ minHeap }

func (h maxHeap) Less(i, j int) bool { return h.minHeap[i] > h.minHeap[j] }
