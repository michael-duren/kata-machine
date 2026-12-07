// Package fenwick is the binary indexed tree kata.
package fenwick

// Fenwick supports point updates and prefix sums over indices 0..n-1 in O(log n).
type Fenwick struct {
	tree []int
}

// New returns a tree of n zeros (stored 1-indexed internally).
func New(n int) *Fenwick {
	return &Fenwick{tree: make([]int, n+1)}
}

// Add adds delta at index i. Template: for j := i+1; j < len(tree); j += j & -j { tree[j] += delta }.
func (f *Fenwick) Add(i, delta int) {
	for j := i + 1; j < len(f.tree); j += j & -j {
		f.tree[j] += delta
	}
}

// PrefixSum returns the sum of indices 0..i inclusive. Template: for j := i+1; j > 0; j -= j & -j { sum += tree[j] }.
func (f *Fenwick) PrefixSum(i int) int {
	sum := 0
	for j := i + 1; j > 0; j -= j & -j {
		sum += f.tree[j]
	}
	return sum
}

// RangeSum returns the sum of indices l..r inclusive.
func (f *Fenwick) RangeSum(l, r int) int {
	if l == 0 {
		return f.PrefixSum(r)
	}
	return f.PrefixSum(r) - f.PrefixSum(l-1)
}
