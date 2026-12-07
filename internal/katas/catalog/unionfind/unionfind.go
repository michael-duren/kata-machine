// Package unionfind is the disjoint set union kata.
package unionfind

// UnionFind tracks disjoint sets over elements 0..n-1.
type UnionFind struct {
	parent []int
	size   []int
	count  int
}

// New returns n singleton sets. Template: parent[i] = i, size[i] = 1, count = n.
func New(n int) *UnionFind {
	uf := &UnionFind{parent: make([]int, n), size: make([]int, n), count: n}
	for i := range n {
		uf.parent[i] = i
		uf.size[i] = 1
	}
	return uf
}

// Find returns x's set representative, compressing the path: parent[x] = Find(parent[x]).
func (uf *UnionFind) Find(x int) int {
	if uf.parent[x] != x {
		uf.parent[x] = uf.Find(uf.parent[x])
	}
	return uf.parent[x]
}

// Union merges the sets of a and b (smaller under larger) and reports whether they were separate.
func (uf *UnionFind) Union(a, b int) bool {
	ra, rb := uf.Find(a), uf.Find(b)
	if ra == rb {
		return false
	}
	if uf.size[ra] < uf.size[rb] {
		ra, rb = rb, ra
	}
	uf.parent[rb] = ra
	uf.size[ra] += uf.size[rb]
	uf.count--
	return true
}

// Connected reports whether a and b are in the same set.
func (uf *UnionFind) Connected(a, b int) bool {
	return uf.Find(a) == uf.Find(b)
}

// Count returns the number of disjoint sets.
func (uf *UnionFind) Count() int {
	return uf.count
}

// SizeOf returns the size of x's set.
func (uf *UnionFind) SizeOf(x int) int {
	return uf.size[uf.Find(x)]
}
