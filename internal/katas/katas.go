// Package katas holds the kata catalog: metadata, reference solutions, their tests, and generated practice stubs.
package katas

import (
	"embed"
	"fmt"
	"path"
	"slices"
)

//go:embed catalog
var files embed.FS

// Kata describes one exercise backed by a reference package under catalog/<Pkg>.
type Kata struct {
	ID       string
	Pkg      string
	Category string
	Title    string
}

// All returns every kata in catalog order.
func All() []Kata {
	return slices.Clone(catalog)
}

// Find returns the kata whose ID or package name equals name.
func Find(name string) (Kata, bool) {
	for _, k := range catalog {
		if k.ID == name || k.Pkg == name {
			return k, true
		}
	}
	return Kata{}, false
}

// Categories returns category names in catalog order.
func Categories() []string {
	var out []string
	for _, k := range catalog {
		if !slices.Contains(out, k.Category) {
			out = append(out, k.Category)
		}
	}
	return out
}

// InCategory returns the katas in category, in catalog order.
func InCategory(category string) []Kata {
	var out []Kata
	for _, k := range catalog {
		if k.Category == category {
			out = append(out, k)
		}
	}
	return out
}

// Solution returns the reference implementation source.
func (k Kata) Solution() ([]byte, error) {
	return k.read(k.Pkg + ".go")
}

// Test returns the test file source shared by the reference and the practice stub.
func (k Kata) Test() ([]byte, error) {
	return k.read(k.Pkg + "_test.go")
}

// Stub returns the practice skeleton generated from the reference implementation; hints keeps "Template:" notes.
func (k Kata) Stub(hints bool) ([]byte, error) {
	src, err := k.Solution()
	if err != nil {
		return nil, err
	}
	return Stub(src, hints)
}

func (k Kata) read(name string) ([]byte, error) {
	b, err := files.ReadFile(path.Join("catalog", k.Pkg, name))
	if err != nil {
		return nil, fmt.Errorf("kata %s: %w", k.ID, err)
	}
	return b, nil
}

const (
	twoPointers   = "two-pointers"
	slidingWindow = "sliding-window"
	prefixSums    = "prefix-sums"
	binarySearch  = "binary-search"
	linkedList    = "linked-list"
	stack         = "stack"
	heaps         = "heap"
	trees         = "trees"
	graphs        = "graphs"
	shortestPaths = "shortest-paths"
	backtracking  = "backtracking"
	dp            = "dynamic-programming"
	strs          = "strings"
	intervals     = "intervals"
	sorting       = "sorting"
	structures    = "data-structures"
	math          = "math-bits"
)

var catalog = []Kata{
	{"two-sum-sorted", "twosumsorted", twoPointers, "Two sum on a sorted array (opposite ends)"},
	{"three-sum", "threesum", twoPointers, "3Sum (sort + two pointers + dedupe)"},
	{"container-water", "containerwater", twoPointers, "Container with most water (greedy pointers)"},
	{"dedup-sorted", "dedupsorted", twoPointers, "Remove duplicates / move zeroes (read/write pointers)"},
	{"sort-colors", "sortcolors", twoPointers, "Dutch national flag (three-way partition)"},
	{"trapping-rain", "trappingrain", twoPointers, "Trapping rain water (pointers + running max)"},

	{"max-sum-window", "maxsumwindow", slidingWindow, "Max sum of k consecutive (fixed window)"},
	{"longest-unique", "longestunique", slidingWindow, "Longest substring without repeats (variable window)"},
	{"min-window", "minwindow", slidingWindow, "Minimum window substring (covering window)"},
	{"k-distinct", "kdistinct", slidingWindow, "At most / exactly k distinct (atMost trick)"},

	{"subarray-sum", "subarraysum", prefixSums, "Subarray sum equals k (prefix + hash map)"},
	{"kadane", "kadane", prefixSums, "Maximum subarray sum / product (Kadane)"},
	{"prefix-sum-2d", "prefixsum2d", prefixSums, "1D and 2D prefix sum range queries"},

	{"binary-search", "binarysearch", binarySearch, "Classic binary search + flattened matrix"},
	{"bounds", "bounds", binarySearch, "Lower bound / upper bound / search range"},
	{"search-answer", "searchanswer", binarySearch, "Binary search on the answer (Koko, ship capacity)"},
	{"rotated-search", "rotatedsearch", binarySearch, "Search / min in a rotated sorted array"},

	{"reverse-list", "reverselist", linkedList, "Reverse a linked list (iterative, recursive, sublist)"},
	{"list-cycle", "listcycle", linkedList, "Floyd cycle detection, cycle start, middle node"},
	{"merge-lists", "mergelists", linkedList, "Merge two sorted lists + merge sort a list"},
	{"remove-nth", "removenth", linkedList, "Remove n-th from end (dummy + gap pointers)"},

	{"valid-parens", "validparens", stack, "Valid parentheses + evaluate RPN"},
	{"next-greater", "nextgreater", stack, "Next greater element / daily temperatures (monotonic stack)"},
	{"sliding-max", "slidingmax", stack, "Sliding window maximum (monotonic deque)"},
	{"largest-rectangle", "largestrect", stack, "Largest rectangle in histogram"},

	{"min-heap", "minheap", heaps, "Binary min-heap from scratch (sift up / sift down)"},
	{"top-k", "topk", heaps, "Top k frequent (size-k heap) + k closest"},
	{"merge-k-sorted", "mergeksorted", heaps, "K-way merge with a heap"},
	{"median-stream", "medianstream", heaps, "Running median (two heaps)"},

	{"tree-traversal", "treetraversal", trees, "Pre/in/post-order (recursive DFS)"},
	{"iterative-traversal", "iterativetraversal", trees, "Pre/in/post-order with an explicit stack"},
	{"level-order", "levelorder", trees, "Level order / right side view / zigzag (tree BFS)"},
	{"tree-depth", "treedepth", trees, "Max/min depth, balanced, symmetric (bottom-up)"},
	{"tree-diameter", "treediameter", trees, "Diameter + max path sum (return height, track global)"},
	{"valid-bst", "validbst", trees, "Validate BST (bounds) + kth smallest"},
	{"bst", "bst", trees, "BST insert / search / delete"},
	{"lca", "lca", trees, "Lowest common ancestor (binary tree and BST)"},
	{"tree-codec", "treecodec", trees, "Serialize / deserialize a binary tree"},
	{"tree-build", "treebuild", trees, "Build tree from preorder + inorder, sorted array to BST"},

	{"graph-bfs", "graphbfs", graphs, "BFS order, distances, shortest path (adjacency list)"},
	{"graph-dfs", "graphdfs", graphs, "DFS recursive + iterative, components, all paths"},
	{"grid-bfs", "gridbfs", graphs, "Shortest path in a grid + knight moves"},
	{"islands", "islands", graphs, "Number of islands / max area (grid flood fill)"},
	{"multi-source-bfs", "multisourcebfs", graphs, "Rotting oranges / nearest zero (multi-source BFS)"},
	{"word-ladder", "wordladder", graphs, "Word ladder / open the lock (implicit graph BFS)"},
	{"topo-kahn", "topokahn", graphs, "Topological sort with in-degrees (Kahn)"},
	{"cycle-directed", "cycledirected", graphs, "Cycle detection (3-color DFS) + DFS topo order"},
	{"bipartite", "bipartite", graphs, "Bipartite check (two-coloring BFS)"},
	{"union-find", "unionfind", graphs, "Union-find with path compression + union by size"},

	{"dijkstra", "dijkstra", shortestPaths, "Dijkstra with a min-heap"},
	{"bellman-ford", "bellmanford", shortestPaths, "Bellman-Ford + cheapest flights within k stops"},
	{"floyd-warshall", "floydwarshall", shortestPaths, "Floyd-Warshall all pairs"},
	{"mst-kruskal", "kruskal", shortestPaths, "Minimum spanning tree (Kruskal + DSU)"},
	{"mst-prim", "prim", shortestPaths, "Minimum spanning tree (Prim + heap)"},

	{"subsets", "subsets", backtracking, "Subsets (with and without duplicates)"},
	{"permutations", "permutations", backtracking, "Permutations (with and without duplicates)"},
	{"combinations", "combinations", backtracking, "Combinations n choose k + phone letters"},
	{"combination-sum", "combinationsum", backtracking, "Combination sum (reuse / use once)"},
	{"n-queens", "nqueens", backtracking, "N-Queens count + boards"},
	{"word-search", "wordsearch", backtracking, "Word search on a grid"},

	{"house-robber", "houserobber", dp, "House robber (line, circle) + climbing stairs"},
	{"coin-change", "coinchange", dp, "Coin change: min coins + number of ways"},
	{"lis", "lis", dp, "Longest increasing subsequence (n log n and n^2)"},
	{"lcs", "lcs", dp, "Longest common subsequence / substring"},
	{"edit-distance", "editdistance", dp, "Edit distance (Levenshtein)"},
	{"knapsack", "knapsack", dp, "0/1 knapsack + partition equal subset sum"},
	{"grid-paths", "gridpaths", dp, "Unique paths, min path sum, maximal square"},
	{"word-break", "wordbreak", dp, "Word break + decode ways"},

	{"palindromes", "palindromes", strs, "Longest palindrome / count / valid (expand around center)"},
	{"kmp", "kmp", strs, "KMP prefix function + pattern search"},
	{"trie", "trie", strs, "Trie insert / search / prefix count"},

	{"merge-intervals", "mergeintervals", intervals, "Merge / insert intervals, erase overlaps"},
	{"meeting-rooms", "meetingrooms", intervals, "Meeting rooms + max overlap (sweep line)"},

	{"merge-sort", "mergesort", sorting, "Merge sort + count inversions"},
	{"quick-sort", "quicksort", sorting, "Quicksort with Lomuto partition"},
	{"quickselect", "quickselect", sorting, "Kth largest (quickselect)"},

	{"lru-cache", "lrucache", structures, "LRU cache (hash map + doubly linked list)"},
	{"fenwick", "fenwick", structures, "Fenwick tree (binary indexed tree)"},
	{"segment-tree", "segmenttree", structures, "Segment tree (iterative, point update, range query)"},

	{"number-theory", "numbertheory", math, "GCD / LCM, sieve, fast modular power"},
	{"bits", "bits", math, "Bit tricks: popcount, power of two, XOR, masks"},
}
