// Package katas holds the kata catalog: metadata, reference solutions, their tests, and generated practice stubs.
package katas

import (
	"embed"
	"fmt"
	"path"
	"slices"
	"strings"
)

//go:embed catalog
var files embed.FS

const guideFile = "GUIDE.md"

// Kata describes one template backed by a reference package under catalog/<Pkg>.
// Problems lists the NeetCode 150 problems (and a few close relatives) the template is the core of.
type Kata struct {
	ID       string
	Pkg      string
	Section  string
	Title    string
	Problems []string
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

// Sections returns section names in catalog order.
func Sections() []string {
	var out []string
	for _, k := range catalog {
		if !slices.Contains(out, k.Section) {
			out = append(out, k.Section)
		}
	}
	return out
}

// InSection returns the katas in section, in catalog order.
func InSection(section string) []Kata {
	var out []Kata
	for _, k := range catalog {
		if k.Section == section {
			out = append(out, k)
		}
	}
	return out
}

// ForProblem returns the katas whose problem list contains query (case-insensitive substring), in catalog order.
func ForProblem(query string) []Kata {
	q := strings.ToLower(strings.TrimSpace(query))
	var out []Kata
	if q == "" {
		return out
	}
	for _, k := range catalog {
		for _, p := range k.Problems {
			if strings.Contains(strings.ToLower(p), q) {
				out = append(out, k)
				break
			}
		}
	}
	return out
}

// Solution returns the reference implementation source.
func (k Kata) Solution() ([]byte, error) {
	return k.read(k.Pkg + ".go")
}

// Guide returns the template's GUIDE.md: what it is for, how to spot it, the idea, steps, an example, and pitfalls.
func (k Kata) Guide() ([]byte, error) {
	return k.read(guideFile)
}

// Test returns the test file source shared by the reference and the practice stub; a variant keeps only its tests.
func (k Kata) Test(variant string) ([]byte, error) {
	src, err := k.read(k.Pkg + "_test.go")
	if err != nil || variant == "" {
		return src, err
	}
	v, err := k.Variant(variant)
	if err != nil {
		return nil, err
	}
	return FilterTests(src, v.Tests)
}

// Stub returns the practice skeleton generated from the reference implementation, limited to variant's functions
// unless variant is empty; hints keeps "Template:" notes.
func (k Kata) Stub(variant string, hints bool) ([]byte, error) {
	src, err := k.Solution()
	if err != nil {
		return nil, err
	}
	if variant == "" {
		return Stub(src, hints)
	}
	v, err := k.Variant(variant)
	if err != nil {
		return nil, err
	}
	return Stub(src, hints, v.Funcs...)
}

func (k Kata) read(name string) ([]byte, error) {
	b, err := files.ReadFile(path.Join("catalog", k.Pkg, name))
	if err != nil {
		return nil, fmt.Errorf("kata %s: %w", k.ID, err)
	}
	return b, nil
}

const (
	arraysHashing  = "arrays-hashing"
	twoPointers    = "two-pointers"
	slidingWindow  = "sliding-window"
	binarySearch   = "binary-search"
	linkedList     = "linked-list"
	stack          = "stack"
	trees          = "trees"
	tries          = "tries"
	backtracking   = "backtracking"
	graphs         = "graphs"
	advancedGraphs = "advanced-graphs"
	dp             = "dp"
	intervals      = "intervals"
	greedyBits     = "greedy-bits"
)

func ps(names ...string) []string { return names }

var catalog = []Kata{
	{"prefix-sum", "subarraysum", arraysHashing, "Prefix sum + hash map count, prefix/suffix products",
		ps("Product of Array Except Self", "Subarray Sum Equals K", "Range Sum Query 2D")},
	{"bucket-sort", "bucketsort", arraysHashing, "Count, then bucket by frequency",
		ps("Top K Frequent Elements", "Sort Characters By Frequency")},

	{"opposite-ends", "oppositeends", twoPointers, "Pointers from both ends",
		ps("Valid Palindrome", "Two Sum II Input Array Is Sorted", "3Sum", "Container With Most Water", "Trapping Rain Water")},
	{"read-write", "dedupsorted", twoPointers, "Read/write (fast/slow) pointers compacting in place",
		ps("Remove Duplicates from Sorted Array", "Move Zeroes", "Remove Element")},

	{"variable-window", "varwindow", slidingWindow, "Variable window: longest (shrink while invalid) and shortest (shrink while valid)",
		ps("Longest Substring Without Repeating Characters", "Longest Repeating Character Replacement",
			"Minimum Window Substring", "Best Time to Buy And Sell Stock", "Minimum Size Subarray Sum")},
	{"fixed-window", "fixedwindow", slidingWindow, "Fixed window: slide sums and [26]int counts",
		ps("Permutation In String", "Find All Anagrams in a String")},
	{"monotonic-deque", "slidingmax", slidingWindow, "Monotonic deque window max",
		ps("Sliding Window Maximum")},

	{"binary-search", "binarysearch", binarySearch, "Exact search that may miss (-1), flattened matrix",
		ps("Binary Search", "Search a 2D Matrix")},
	{"bounds", "bounds", binarySearch, "Lower / upper bound, first and last position",
		ps("Find First and Last Position of Element in Sorted Array", "Search Insert Position", "Median of Two Sorted Arrays")},
	{"nearest", "nearest", binarySearch, "Floor / ceil / closest value",
		ps("Time Based Key Value Store", "Find K Closest Elements")},
	{"search-answer", "searchanswer", binarySearch, "First/Last true of a monotone predicate (search on the answer)",
		ps("Koko Eating Bananas", "Capacity To Ship Packages Within D Days", "Find Minimum In Rotated Sorted Array", "Sqrt(x)")},
	{"rotated", "rotatedsearch", binarySearch, "Search and min in a rotated sorted array",
		ps("Search In Rotated Sorted Array", "Find Minimum In Rotated Sorted Array")},

	{"reverse-list", "reverselist", linkedList, "Reverse a list (iterative, recursive, sublist)",
		ps("Reverse Linked List", "Reorder List", "Reverse Nodes In K Group", "Palindrome Linked List")},
	{"dummy-merge", "mergelists", linkedList, "Dummy head merge + merge sort a list",
		ps("Merge Two Sorted Lists", "Merge K Sorted Lists", "Add Two Numbers", "Sort List")},
	{"fast-slow", "listcycle", linkedList, "Fast/slow pointers: cycle, cycle start, middle",
		ps("Linked List Cycle", "Find The Duplicate Number", "Reorder List", "Middle of the Linked List")},
	{"gap-pointers", "removenth", linkedList, "Dummy + gap pointers",
		ps("Remove Nth Node From End of List")},

	{"monotonic-stack", "nextgreater", stack, "Monotonic stack: next greater, days until warmer, circular",
		ps("Daily Temperatures", "Car Fleet", "Largest Rectangle In Histogram", "Online Stock Span", "Next Greater Element")},

	{"tree-dfs", "treediameter", trees, "Tree DFS: bottom-up with a global answer, top-down with state",
		ps("Maximum Depth of Binary Tree", "Diameter of Binary Tree", "Balanced Binary Tree", "Binary Tree Maximum Path Sum",
			"Count Good Nodes In Binary Tree", "Invert Binary Tree", "Same Tree", "Subtree of Another Tree")},
	{"tree-bfs", "levelorder", trees, "Tree BFS level by level",
		ps("Binary Tree Level Order Traversal", "Binary Tree Right Side View", "Binary Tree Zigzag Level Order Traversal")},
	{"bst", "validbst", trees, "BST bounds check + iterative inorder",
		ps("Validate Binary Search Tree", "Kth Smallest Element In a Bst", "Lowest Common Ancestor of a Binary Search Tree")},

	{"trie", "trie", tries, "Trie insert / search / prefix",
		ps("Implement Trie Prefix Tree", "Design Add And Search Words Data Structure", "Word Search II")},

	{"start-index", "subsets", backtracking, "Backtracking with a start index (and skipping duplicates)",
		ps("Subsets", "Subsets II", "Palindrome Partitioning", "Letter Combinations of a Phone Number")},
	{"combination-sum", "combinationsum", backtracking, "Target-sum backtracking with pruning",
		ps("Combination Sum", "Combination Sum II")},
	{"used-array", "permutations", backtracking, "Backtracking with a used[] array",
		ps("Permutations", "Permutations II", "N Queens", "Generate Parentheses")},
	{"grid-backtrack", "wordsearch", backtracking, "Grid backtracking: mark, recurse 4 ways, unmark",
		ps("Word Search", "Word Search II")},

	{"adjacency-list", "adjlist", graphs, "Edge list to adjacency list, count components, valid tree",
		ps("Graph Valid Tree", "Number of Connected Components In An Undirected Graph", "Clone Graph")},
	{"graph-bfs", "graphbfs", graphs, "BFS on an adjacency list: order, distances, path",
		ps("Clone Graph", "Shortest Path in Binary Matrix", "Find if Path Exists in Graph")},
	{"graph-dfs", "graphdfs", graphs, "DFS recursive and iterative, all paths in a DAG",
		ps("Clone Graph", "All Paths From Source to Target", "Number of Connected Components In An Undirected Graph")},
	{"grid-dfs", "islands", graphs, "Grid flood fill",
		ps("Number of Islands", "Max Area of Island", "Surrounded Regions", "Pacific Atlantic Water Flow")},
	{"grid-bfs", "gridbfs", graphs, "Grid BFS with a dirs array",
		ps("Shortest Path in Binary Matrix", "Rotting Oranges", "Walls And Gates")},
	{"multi-source-bfs", "multisourcebfs", graphs, "Multi-source BFS from every source at once",
		ps("Rotting Oranges", "Walls And Gates", "Pacific Atlantic Water Flow", "01 Matrix")},
	{"implicit-bfs", "wordladder", graphs, "BFS over generated neighbor states",
		ps("Word Ladder", "Open the Lock")},
	{"topo-sort", "topokahn", graphs, "Kahn topological sort",
		ps("Course Schedule", "Course Schedule II", "Alien Dictionary")},
	{"cycle-detection", "cycledirected", graphs, "3-color DFS cycle detection + DFS topo order",
		ps("Course Schedule", "Course Schedule II", "Graph Valid Tree")},
	{"union-find", "unionfind", graphs, "Union-find with path compression + union by size",
		ps("Redundant Connection", "Graph Valid Tree", "Number of Connected Components In An Undirected Graph",
			"Min Cost to Connect All Points", "Accounts Merge")},

	{"dijkstra", "dijkstra", advancedGraphs, "Dijkstra with container/heap (heap type provided)",
		ps("Network Delay Time", "Swim In Rising Water", "Path With Minimum Effort")},
	{"mst", "kruskal", advancedGraphs, "Kruskal MST (sort edges + union-find)",
		ps("Min Cost to Connect All Points")},
	{"bellman-ford", "bellmanford", advancedGraphs, "Bellman-Ford and k-round relaxation",
		ps("Cheapest Flights Within K Stops", "Network Delay Time")},

	{"dp-1d", "houserobber", dp, "1D DP with rolling variables",
		ps("Climbing Stairs", "Min Cost Climbing Stairs", "House Robber", "House Robber II", "Decode Ways")},
	{"dp-2d-strings", "lcs", dp, "2D DP table over two strings",
		ps("Longest Common Subsequence", "Edit Distance", "Interleaving String", "Distinct Subsequences")},
	{"dp-grid", "gridpaths", dp, "Grid DP with one rolling row",
		ps("Unique Paths", "Minimum Path Sum", "Maximal Square", "Longest Increasing Path In a Matrix")},
	{"knapsack-01", "knapsack", dp, "0/1 knapsack (capacity loop downward)",
		ps("Partition Equal Subset Sum", "Target Sum", "Last Stone Weight II")},
	{"knapsack-unbounded", "coinchange", dp, "Unbounded knapsack: min coins and number of ways",
		ps("Coin Change", "Coin Change II", "Word Break", "Perfect Squares")},
	{"lis", "lis", dp, "Longest increasing subsequence (n log n and n^2)",
		ps("Longest Increasing Subsequence", "Russian Doll Envelopes")},

	{"merge-intervals", "mergeintervals", intervals, "Sort by start and merge / insert / erase overlaps",
		ps("Merge Intervals", "Insert Interval", "Non Overlapping Intervals", "Minimum Interval to Include Each Query")},
	{"sweep-line", "meetingrooms", intervals, "Sweep line over starts and ends",
		ps("Meeting Rooms", "Meeting Rooms II", "Car Pooling")},

	{"kadane", "kadane", greedyBits, "Kadane max subarray sum / product",
		ps("Maximum Subarray", "Maximum Product Subarray", "Best Time to Buy And Sell Stock")},
	{"bits", "bits", greedyBits, "Bit tricks: n&(n-1), XOR, dp over bits, masks",
		ps("Single Number", "Number of 1 Bits", "Counting Bits", "Missing Number", "Reverse Bits")},
}
