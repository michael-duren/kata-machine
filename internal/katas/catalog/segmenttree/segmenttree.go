// Package segmenttree is the iterative segment tree kata (point update, range query).
package segmenttree

// SegmentTree supports point updates and range-sum queries in O(log n); swap + for min/max to change the query.
type SegmentTree struct {
	n    int
	tree []int
}

// New builds a tree over nums. Template: leaves at tree[n+i]; parents tree[i] = tree[2i] + tree[2i+1] for i = n-1..1.
func New(nums []int) *SegmentTree {
	n := len(nums)
	tree := make([]int, 2*n)
	copy(tree[n:], nums)
	for i := n - 1; i > 0; i-- {
		tree[i] = tree[2*i] + tree[2*i+1]
	}
	return &SegmentTree{n: n, tree: tree}
}

// Update sets index i to val and fixes every ancestor by walking i = (i + n) / 2 up to the root.
func (s *SegmentTree) Update(i, val int) {
	i += s.n
	s.tree[i] = val
	for i > 1 {
		i /= 2
		s.tree[i] = s.tree[2*i] + s.tree[2*i+1]
	}
}

// Query returns the sum of indices l..r inclusive.
// Template: l += n, r += n+1; while l < r { if l odd take l++; if r odd take --r; l /= 2; r /= 2 }.
func (s *SegmentTree) Query(l, r int) int {
	sum := 0
	for l, r = l+s.n, r+s.n+1; l < r; l, r = l/2, r/2 {
		if l&1 == 1 {
			sum += s.tree[l]
			l++
		}
		if r&1 == 1 {
			r--
			sum += s.tree[r]
		}
	}
	return sum
}
