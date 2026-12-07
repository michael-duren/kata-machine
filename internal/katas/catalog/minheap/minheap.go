// Package minheap is the binary heap from scratch kata.
package minheap

// MinHeap is an array-backed binary min-heap of ints.
type MinHeap struct {
	data []int
}

// New returns an empty heap.
func New() *MinHeap {
	return &MinHeap{}
}

// Len returns the number of elements.
func (h *MinHeap) Len() int {
	return len(h.data)
}

// Push adds x. Template: append, then sift up while the parent (i-1)/2 is larger.
func (h *MinHeap) Push(x int) {
	h.data = append(h.data, x)
	i := len(h.data) - 1
	for i > 0 {
		p := (i - 1) / 2
		if h.data[p] <= h.data[i] {
			break
		}
		h.data[p], h.data[i] = h.data[i], h.data[p]
		i = p
	}
}

// Peek returns the smallest element without removing it; ok is false when empty.
func (h *MinHeap) Peek() (int, bool) {
	if len(h.data) == 0 {
		return 0, false
	}
	return h.data[0], true
}

// Pop removes and returns the smallest element; ok is false when empty.
// Template: move the last element to the root, then sift down toward the smaller child 2i+1 / 2i+2.
func (h *MinHeap) Pop() (int, bool) {
	if len(h.data) == 0 {
		return 0, false
	}
	top := h.data[0]
	last := len(h.data) - 1
	h.data[0] = h.data[last]
	h.data = h.data[:last]
	i := 0
	for {
		smallest := i
		for _, c := range []int{2*i + 1, 2*i + 2} {
			if c < len(h.data) && h.data[c] < h.data[smallest] {
				smallest = c
			}
		}
		if smallest == i {
			break
		}
		h.data[i], h.data[smallest] = h.data[smallest], h.data[i]
		i = smallest
	}
	return top, true
}
